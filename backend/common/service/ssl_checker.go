package service

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha1"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"math/big"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/mirza-simsek/net-scope/backend/common/model"
)

const sslExpiringSoonThreshold = 30 * 24 * time.Hour

type ISSLCheckService interface {
	Check(ctx context.Context, input model.SSLCheckInput) (model.SSLCheckResult, error)
}

type SSLCheckService struct {
	defaultTimeout time.Duration
}

func NewSSLCheckService(defaultTimeout time.Duration) SSLCheckService {
	return SSLCheckService{defaultTimeout: defaultTimeout}
}

func (s SSLCheckService) Check(ctx context.Context, input model.SSLCheckInput) (model.SSLCheckResult, error) {
	target, err := normalizeTarget(input.Target)
	if err != nil {
		return model.SSLCheckResult{}, err
	}

	port := input.Port
	if port == 0 {
		port = 443
	}
	if port < 1 || port > 65535 {
		return model.SSLCheckResult{}, errors.New("port 1 ile 65535 arasında olmalıdır")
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

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	start := time.Now()
	address := net.JoinHostPort(target, strconv.Itoa(port))
	dialer := net.Dialer{Timeout: timeout}

	rawConn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return model.SSLCheckResult{}, fmt.Errorf("%s:%d adresine bağlanılamadı", target, port)
	}
	defer rawConn.Close()

	tlsConn := tls.Client(rawConn, &tls.Config{
		ServerName: target,
		// Sertifika geçersiz olsa bile ham sertifikayı alabilmek için doğrulamayı
		// burada kapatıp aşağıda leaf.Verify() ile manuel yapıyoruz; böylece
		// süresi dolmuş/güvenilmeyen CA/hostname uyuşmazlığı ayrı ayrı sınıflandırılabiliyor.
		InsecureSkipVerify: true,
	})
	if deadline, ok := ctx.Deadline(); ok {
		_ = tlsConn.SetDeadline(deadline)
	}

	if err := tlsConn.Handshake(); err != nil {
		return model.SSLCheckResult{}, fmt.Errorf("%s:%d ile TLS bağlantısı kurulamadı", target, port)
	}
	defer tlsConn.Close()

	duration := time.Since(start)
	state := tlsConn.ConnectionState()
	if len(state.PeerCertificates) == 0 {
		return model.SSLCheckResult{}, errors.New("sunucu sertifika göndermedi")
	}

	leaf := state.PeerCertificates[0]
	intermediates := x509.NewCertPool()
	for _, cert := range state.PeerCertificates[1:] {
		intermediates.AddCert(cert)
	}

	result := model.SSLCheckResult{
		Target:             target,
		Port:               port,
		Issuer:             leaf.Issuer.CommonName,
		NotBefore:          leaf.NotBefore,
		NotAfter:           leaf.NotAfter,
		DaysUntilExpiry:    int(time.Until(leaf.NotAfter).Hours() / 24),
		Duration:           duration,
		CheckedAt:          time.Now(),
		SerialNumber:       formatSerialNumber(leaf.SerialNumber),
		SignatureAlgorithm: leaf.SignatureAlgorithm.String(),
		FingerprintSHA1:    fmt.Sprintf("%X", sha1.Sum(leaf.Raw)),
		FingerprintMD5:     fmt.Sprintf("%X", md5.Sum(leaf.Raw)),
		Chain:              buildChain(state.PeerCertificates),
	}

	_, verifyErr := leaf.Verify(x509.VerifyOptions{
		DNSName:       target,
		Intermediates: intermediates,
		CurrentTime:   time.Now(),
	})

	switch {
	case verifyErr != nil:
		result.Status, result.Message = classifyVerifyError(verifyErr, target, port)
	case time.Until(leaf.NotAfter) <= sslExpiringSoonThreshold:
		result.Status = model.SSLStatusExpiringSoon
		result.Message = fmt.Sprintf("%s:%d sertifikasının süresi %d gün içinde doluyor", target, port, result.DaysUntilExpiry)
	default:
		result.Status = model.SSLStatusValid
		result.Message = fmt.Sprintf("%s:%d sertifikası geçerli", target, port)
	}

	return result, nil
}

func formatSerialNumber(serial *big.Int) string {
	raw := serial.Bytes()
	parts := make([]string, len(raw))
	for i, b := range raw {
		parts[i] = fmt.Sprintf("%02x", b)
	}
	return strings.Join(parts, ":")
}

// buildChain, sunucunun TLS handshake sırasında gönderdiği sertifikaları listeler.
// Sunucular kök sertifikayı (self-signed) göndermediği için zincirin sonunda
// her zaman "missing" bir kök girdisi eklenir; ara sertifikaları göndermeyen
// yanlış yapılandırılmış sunucular da bu şekilde tespit edilebilir.
func buildChain(certs []*x509.Certificate) []model.SSLChainCertificate {
	chain := make([]model.SSLChainCertificate, 0, len(certs)+1)

	for i, cert := range certs {
		label := "Sertifikanız"
		if i > 0 {
			label = fmt.Sprintf("Ara Sertifika %d", i)
		}
		chain = append(chain, model.SSLChainCertificate{
			Label:   label,
			Subject: cert.Subject.CommonName,
			Found:   true,
		})
	}

	last := certs[len(certs)-1]
	if !bytes.Equal(last.RawIssuer, last.RawSubject) {
		chain = append(chain, model.SSLChainCertificate{
			Label: "Kök Sertifika",
			Found: false,
		})
	}

	return chain
}

func classifyVerifyError(err error, target string, port int) (string, string) {
	var hostErr x509.HostnameError
	var unknownAuthErr x509.UnknownAuthorityError
	var certInvalidErr x509.CertificateInvalidError

	switch {
	case errors.As(err, &certInvalidErr) && certInvalidErr.Reason == x509.Expired:
		return model.SSLStatusExpired, fmt.Sprintf("%s:%d sertifikasının süresi dolmuş", target, port)
	case errors.As(err, &hostErr):
		return model.SSLStatusInvalid, fmt.Sprintf("sertifika %s hostname'i ile eşleşmiyor", target)
	case errors.As(err, &unknownAuthErr):
		return model.SSLStatusInvalid, "sertifika güvenilmeyen bir yetkili (CA) tarafından imzalanmış"
	default:
		return model.SSLStatusInvalid, fmt.Sprintf("sertifika doğrulanamadı: %v", err)
	}
}
