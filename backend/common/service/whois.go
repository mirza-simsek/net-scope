package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/mirza-simsek/net-scope/backend/common/model"
	"golang.org/x/net/publicsuffix"
)

const (
	ianaWhoisServer   = "whois.iana.org"
	whoisPort         = "43"
	whoisMaxReadBytes = 1 << 20
)

type IWhoisService interface {
	Lookup(ctx context.Context, input model.WhoisInput) (model.WhoisResult, error)
}

type WhoisService struct {
	timeout time.Duration
}

func NewWhoisService(timeout time.Duration) WhoisService {
	return WhoisService{timeout: timeout}
}

func (s WhoisService) Lookup(ctx context.Context, input model.WhoisInput) (model.WhoisResult, error) {
	domain, err := normalizeTarget(input.Domain)
	if err != nil {
		return model.WhoisResult{}, err
	}
	domain = strings.ToLower(domain)
	if net.ParseIP(domain) == nil {
		domain = registrableDomain(domain)
	}

	start := time.Now()

	// Yetkili whois sunucusu uzantıya göre değiştiği için önce IANA'ya sorulur.
	ianaRaw, err := s.query(ctx, ianaWhoisServer, domain)
	if err != nil {
		return model.WhoisResult{}, err
	}

	server := strings.ToLower(firstWhoisValue(ianaRaw, "refer", "whois"))
	if server == "" {
		// Bazı yeni gTLD'ler (.dev, .app vb.) port-43 whois sunmuyor; RDAP'e düşülür.
		return s.lookupRDAP(ctx, domain, start)
	}

	raw, err := s.query(ctx, server, domain)
	if err != nil {
		return model.WhoisResult{}, err
	}

	// Registry cevabı çoğu zaman özet bilgidir; registrar'ın kendi whois
	// sunucusu daha detaylı kayıt döndürdüğü için varsa o da sorgulanır.
	if registrarServer := strings.ToLower(firstWhoisValue(raw, "Registrar WHOIS Server")); registrarServer != "" && registrarServer != server {
		if registrarRaw, err := s.query(ctx, registrarServer, domain); err == nil && strings.TrimSpace(registrarRaw) != "" {
			raw = registrarRaw
			server = registrarServer
		}
	}

	result := parseWhoisResponse(raw)
	if isWhoisNotFound(raw, result) {
		return model.WhoisResult{}, errors.New("domain kaydı bulunamadı")
	}

	result.Domain = domain
	result.WhoisServer = server
	result.Raw = strings.TrimSpace(raw)
	result.Duration = time.Since(start)
	result.CheckedAt = time.Now()

	return result, nil
}

func (s WhoisService) query(ctx context.Context, server, domain string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	dialer := net.Dialer{Timeout: s.timeout}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(server, whoisPort))
	if err != nil {
		return "", fmt.Errorf("%s sunucusuna bağlanılamadı", server)
	}
	defer conn.Close()

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}

	if _, err := fmt.Fprintf(conn, "%s\r\n", domain); err != nil {
		return "", fmt.Errorf("%s sunucusuna sorgu gönderilemedi", server)
	}

	data, err := io.ReadAll(io.LimitReader(conn, whoisMaxReadBytes))
	if err != nil {
		return "", fmt.Errorf("%s sunucusundan cevap okunamadı", server)
	}

	return string(data), nil
}

type rdapDomain struct {
	Status []string `json:"status"`
	Events []struct {
		Action string `json:"eventAction"`
		Date   string `json:"eventDate"`
	} `json:"events"`
	Nameservers []struct {
		LdhName string `json:"ldhName"`
	} `json:"nameservers"`
	Entities []struct {
		Roles      []string `json:"roles"`
		VcardArray []any    `json:"vcardArray"`
	} `json:"entities"`
}

func (s WhoisService) lookupRDAP(ctx context.Context, domain string, start time.Time) (model.WhoisResult, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	// rdap.org, domaini uzantısının yetkili RDAP sunucusuna yönlendirir.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://rdap.org/domain/"+url.PathEscape(domain), nil)
	if err != nil {
		return model.WhoisResult{}, errors.New("rdap isteği oluşturulamadı")
	}
	req.Header.Set("Accept", "application/rdap+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return model.WhoisResult{}, errors.New("rdap sunucusuna ulaşılamadı")
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return model.WhoisResult{}, errors.New("domain kaydı bulunamadı")
	}
	if resp.StatusCode != http.StatusOK {
		return model.WhoisResult{}, errors.New("bu uzantı için whois bilgisi alınamadı")
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, whoisMaxReadBytes))
	if err != nil {
		return model.WhoisResult{}, errors.New("rdap cevabı okunamadı")
	}

	result, err := parseRDAPResponse(body)
	if err != nil {
		return model.WhoisResult{}, err
	}

	result.Domain = domain
	result.WhoisServer = resp.Request.URL.Host
	result.Duration = time.Since(start)
	result.CheckedAt = time.Now()

	return result, nil
}

func parseRDAPResponse(body []byte) (model.WhoisResult, error) {
	var doc rdapDomain
	if err := json.Unmarshal(body, &doc); err != nil {
		return model.WhoisResult{}, errors.New("rdap cevabı çözümlenemedi")
	}

	result := model.WhoisResult{
		Status: dedupeWhoisValues(doc.Status),
	}

	for _, event := range doc.Events {
		switch event.Action {
		case "registration":
			result.CreatedAt = event.Date
		case "last changed":
			result.UpdatedAt = event.Date
		case "expiration":
			result.ExpiresAt = event.Date
		}
	}

	for _, nameServer := range doc.Nameservers {
		if nameServer.LdhName != "" {
			result.NameServers = append(result.NameServers, strings.ToLower(nameServer.LdhName))
		}
	}
	result.NameServers = dedupeWhoisValues(result.NameServers)

	for _, entity := range doc.Entities {
		if slices.Contains(entity.Roles, "registrar") {
			result.Registrar = vcardFullName(entity.VcardArray)
			break
		}
	}

	var pretty bytes.Buffer
	if err := json.Indent(&pretty, body, "", "  "); err == nil {
		result.Raw = pretty.String()
	} else {
		result.Raw = string(body)
	}

	return result, nil
}

// vCard yapısı ["vcard", [["fn", {}, "text", "Registrar Adı"], ...]] şeklindedir.
func vcardFullName(vcard []any) string {
	if len(vcard) < 2 {
		return ""
	}

	fields, ok := vcard[1].([]any)
	if !ok {
		return ""
	}

	for _, field := range fields {
		parts, ok := field.([]any)
		if !ok || len(parts) < 4 {
			continue
		}
		if name, _ := parts[0].(string); name != "fn" {
			continue
		}
		value, _ := parts[3].(string)
		return value
	}

	return ""
}

// Whois kayıtları subdomain için değil kayıtlı ana domain için tutulur;
// "tr.tradingview.com" gibi girdiler public suffix listesine göre
// "tradingview.com"a indirgenir (.com.tr, .co.uk gibi uzantılar dahil).
func registrableDomain(host string) string {
	host = strings.Trim(host, ".")
	if registrable, err := publicsuffix.EffectiveTLDPlusOne(host); err == nil {
		return registrable
	}
	return strings.TrimPrefix(host, "www.")
}

func isWhoisNotFound(raw string, result model.WhoisResult) bool {
	if result.Registrar != "" || result.CreatedAt != "" || len(result.NameServers) > 0 {
		return false
	}

	lower := strings.ToLower(raw)
	for _, pattern := range []string{"no match", "not found", "no data found", "no entries found", "available for registration"} {
		if strings.Contains(lower, pattern) {
			return true
		}
	}

	return false
}

func parseWhoisResponse(raw string) model.WhoisResult {
	result := model.WhoisResult{
		Registrar:   firstWhoisValue(raw, "Registrar", "registrar"),
		CreatedAt:   firstWhoisValue(raw, "Creation Date", "created", "Registered on", "Registration Time"),
		UpdatedAt:   firstWhoisValue(raw, "Updated Date", "last-update", "changed", "Last updated"),
		ExpiresAt:   firstWhoisValue(raw, "Registry Expiry Date", "Registrar Registration Expiration Date", "Expiry Date", "paid-till", "expires", "Expiration Time"),
		NameServers: allWhoisValues(raw, "Name Server", "nserver"),
		Status:      allWhoisValues(raw, "Domain Status", "status", "state"),
	}

	// "nserver: ns1.example.com 1.2.3.4" gibi satırlarda IP kısmı atılır.
	for i, nameServer := range result.NameServers {
		host, _, _ := strings.Cut(nameServer, " ")
		result.NameServers[i] = strings.ToLower(host)
	}
	result.NameServers = dedupeWhoisValues(result.NameServers)

	// "clientTransferProhibited https://icann.org/epp#..." veya
	// "clientTransferProhibited (https://...)" satırındaki URL kısmı atılır.
	for i, status := range result.Status {
		if idx := strings.Index(status, "http"); idx > 0 {
			status = status[:idx]
		}
		result.Status[i] = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(status), "("))
	}
	result.Status = dedupeWhoisValues(result.Status)

	return result
}

func firstWhoisValue(raw string, keys ...string) string {
	values := whoisValues(raw, keys, true)
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

func allWhoisValues(raw string, keys ...string) []string {
	return whoisValues(raw, keys, false)
}

func whoisValues(raw string, keys []string, firstOnly bool) []string {
	var values []string
	for _, line := range strings.Split(raw, "\n") {
		key, value, found := strings.Cut(line, ":")
		if !found {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}

		for _, wanted := range keys {
			if strings.EqualFold(key, wanted) {
				values = append(values, value)
				if firstOnly {
					return values
				}
				break
			}
		}
	}
	return values
}

func dedupeWhoisValues(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}
