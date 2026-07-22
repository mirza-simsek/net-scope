package service

import (
	"context"
	"errors"
	"fmt"
	"net"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/mirza-simsek/net-scope/backend/common/model"
)

// Koordinatlar sağlayıcının merkez ofisini/şehrini gösterir; anycast nedeniyle
// sorgunun fiziksel olarak gittiği yer değildir, harita görünümü için kullanılır.
var publicDNSServers = []model.DNSServer{
	{Name: "Google", IP: "8.8.8.8", Location: "Mountain View, ABD", Lat: 37.42, Lng: -122.08},
	{Name: "Cloudflare", IP: "1.1.1.1", Location: "San Francisco, ABD", Lat: 37.77, Lng: -122.42},
	{Name: "Quad9", IP: "9.9.9.9", Location: "Zürih, İsviçre", Lat: 47.37, Lng: 8.54},
	{Name: "OpenDNS", IP: "208.67.222.222", Location: "San Jose, ABD", Lat: 37.33, Lng: -121.89},
	{Name: "AdGuard DNS", IP: "94.140.14.14", Location: "Limasol, Kıbrıs", Lat: 34.68, Lng: 33.04},
	{Name: "CleanBrowsing", IP: "185.228.168.9", Location: "Los Angeles, ABD", Lat: 34.05, Lng: -118.24},
	{Name: "Level3", IP: "4.2.2.2", Location: "Denver, ABD", Lat: 39.74, Lng: -104.99},
	{Name: "Vercara (UltraDNS)", IP: "64.6.64.6", Location: "Virginia, ABD", Lat: 39.01, Lng: -77.43},
	{Name: "Yandex DNS", IP: "77.88.8.8", Location: "Moskova, Rusya", Lat: 55.75, Lng: 37.62},
	{Name: "Control D", IP: "76.76.2.0", Location: "Toronto, Kanada", Lat: 43.65, Lng: -79.38},
	{Name: "FortiGuard", IP: "208.91.112.53", Location: "Burnaby, Kanada", Lat: 49.25, Lng: -122.98},
	{Name: "CIRA Canadian Shield", IP: "149.112.121.10", Location: "Ottawa, Kanada", Lat: 45.42, Lng: -75.70},
	{Name: "SkyDNS", IP: "193.58.251.251", Location: "Yekaterinburg, Rusya", Lat: 56.84, Lng: 60.61},
	{Name: "AliDNS", IP: "223.5.5.5", Location: "Hangzhou, Çin", Lat: 30.27, Lng: 120.16},
	{Name: "114DNS", IP: "114.114.114.114", Location: "Nanjing, Çin", Lat: 32.06, Lng: 118.78},
	{Name: "G-Core", IP: "95.85.95.85", Location: "Lüksemburg", Lat: 49.61, Lng: 6.13},
}

type IDNSCheckService interface {
	Check(ctx context.Context, input model.DNSCheckInput) (model.DNSCheckResult, error)
}

type DNSCheckService struct {
	defaultTimeout time.Duration
	servers        []model.DNSServer
}

func NewDNSCheckService(defaultTimeout time.Duration) DNSCheckService {
	return DNSCheckService{defaultTimeout: defaultTimeout, servers: publicDNSServers}
}

func (s DNSCheckService) Check(ctx context.Context, input model.DNSCheckInput) (model.DNSCheckResult, error) {
	domain, err := normalizeTarget(input.Domain)
	if err != nil {
		return model.DNSCheckResult{}, err
	}

	recordType, err := normalizeDNSRecordType(input.RecordType)
	if err != nil {
		return model.DNSCheckResult{}, err
	}

	timeout := s.defaultTimeout
	if input.TimeoutMs > 0 {
		timeout = time.Duration(input.TimeoutMs) * time.Millisecond
	}
	if timeout < 500*time.Millisecond {
		timeout = 500 * time.Millisecond
	}
	if timeout > 10*time.Second {
		timeout = 10 * time.Second
	}

	start := time.Now()
	results := make([]model.DNSServerResult, len(s.servers))

	var wg sync.WaitGroup
	for i, server := range s.servers {
		wg.Add(1)
		go func(i int, server model.DNSServer) {
			defer wg.Done()
			results[i] = queryDNSServer(ctx, server, recordType, domain, timeout)
		}(i, server)
	}
	wg.Wait()

	return model.DNSCheckResult{
		Domain:     domain,
		RecordType: recordType,
		Servers:    results,
		Duration:   time.Since(start),
		CheckedAt:  time.Now(),
	}, nil
}

func normalizeDNSRecordType(raw string) (string, error) {
	recordType := strings.ToUpper(strings.TrimSpace(raw))
	if recordType == "" {
		return "A", nil
	}

	if slices.Contains(model.DNSRecordTypes, recordType) {
		return recordType, nil
	}

	return "", fmt.Errorf("kayıt tipi şunlardan biri olmalıdır: %s", strings.Join(model.DNSRecordTypes, ", "))
}

func queryDNSServer(ctx context.Context, server model.DNSServer, recordType, domain string, timeout time.Duration) model.DNSServerResult {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// PreferGo + özel Dial ile sorgu, işletim sisteminin resolver'ı yerine
	// doğrudan hedef public DNS sunucusuna gönderilir; aracın amacı da
	// aynı soruyu farklı sunuculara sorup cevapları karşılaştırmaktır.
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			dialer := net.Dialer{Timeout: timeout}
			return dialer.DialContext(ctx, network, net.JoinHostPort(server.IP, "53"))
		},
	}

	start := time.Now()
	values, err := lookupDNSRecords(ctx, resolver, recordType, domain)
	result := model.DNSServerResult{
		Server:   server,
		Duration: time.Since(start),
	}

	switch {
	case err != nil:
		result.Status, result.Message = classifyDNSError(err)
	case len(values) == 0:
		result.Status = model.DNSServerStatusNotFound
		result.Message = "kayıt bulunamadı"
	default:
		sort.Strings(values)
		result.Status = model.DNSServerStatusSuccess
		result.Values = values
	}

	return result
}

func lookupDNSRecords(ctx context.Context, resolver *net.Resolver, recordType, domain string) ([]string, error) {
	switch recordType {
	case "A", "AAAA":
		network := "ip4"
		if recordType == "AAAA" {
			network = "ip6"
		}
		ips, err := resolver.LookupIP(ctx, network, domain)
		if err != nil {
			return nil, err
		}
		values := make([]string, len(ips))
		for i, ip := range ips {
			values[i] = ip.String()
		}
		return values, nil
	case "CNAME":
		cname, err := resolver.LookupCNAME(ctx, domain)
		if err != nil {
			return nil, err
		}
		cname = strings.TrimSuffix(cname, ".")
		// LookupCNAME kayıt olmadığında domainin kendisini döndürür;
		// bu durumu "kayıt bulunamadı" olarak ele alıyoruz.
		if strings.EqualFold(cname, domain) {
			return nil, nil
		}
		return []string{cname}, nil
	case "MX":
		records, err := resolver.LookupMX(ctx, domain)
		if err != nil {
			return nil, err
		}
		values := make([]string, len(records))
		for i, record := range records {
			values[i] = fmt.Sprintf("%d %s", record.Pref, strings.TrimSuffix(record.Host, "."))
		}
		return values, nil
	case "NS":
		records, err := resolver.LookupNS(ctx, domain)
		if err != nil {
			return nil, err
		}
		values := make([]string, len(records))
		for i, record := range records {
			values[i] = strings.TrimSuffix(record.Host, ".")
		}
		return values, nil
	case "TXT":
		return resolver.LookupTXT(ctx, domain)
	default:
		return nil, errors.New("desteklenmeyen kayıt tipi")
	}
}

func classifyDNSError(err error) (string, string) {
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		switch {
		case dnsErr.IsNotFound:
			return model.DNSServerStatusNotFound, "kayıt bulunamadı"
		case dnsErr.IsTimeout:
			return model.DNSServerStatusError, "sunucu zaman aşımına uğradı"
		}
	}

	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return model.DNSServerStatusError, "sunucu zaman aşımına uğradı"
	}

	return model.DNSServerStatusError, "sorgu başarısız oldu"
}
