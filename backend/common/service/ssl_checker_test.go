package service

import (
	"context"
	"crypto/x509"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/mirza-simsek/net-scope/backend/common/model"
)

func TestClassifyVerifyError(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus string
	}{
		{
			name:       "süresi dolmuş sertifika",
			err:        x509.CertificateInvalidError{Reason: x509.Expired},
			wantStatus: model.SSLStatusExpired,
		},
		{
			name:       "hostname eşleşmiyor",
			err:        x509.HostnameError{Host: "example.com"},
			wantStatus: model.SSLStatusInvalid,
		},
		{
			name:       "güvenilmeyen CA",
			err:        x509.UnknownAuthorityError{},
			wantStatus: model.SSLStatusInvalid,
		},
		{
			name:       "diğer doğrulama hatası",
			err:        errors.New("bilinmeyen hata"),
			wantStatus: model.SSLStatusInvalid,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, message := classifyVerifyError(tt.err, "example.com", 443)

			if status != tt.wantStatus {
				t.Fatalf("classifyVerifyError() status = %q, want %q", status, tt.wantStatus)
			}
			if message == "" {
				t.Fatalf("classifyVerifyError() boş mesaj döndürdü")
			}
		})
	}
}

func TestSSLCheckServiceGuvenilmeyenCA(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer server.Close()

	serverURL, err := url.Parse(server.URL)
	if err != nil {
		t.Fatalf("sunucu URL'i ayrıştırılamadı: %v", err)
	}

	host, portStr, err := net.SplitHostPort(serverURL.Host)
	if err != nil {
		t.Fatalf("sunucu adresi ayrıştırılamadı: %v", err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		t.Fatalf("sunucu portu ayrıştırılamadı: %v", err)
	}

	svc := NewSSLCheckService(2 * time.Second)
	result, err := svc.Check(context.Background(), model.SSLCheckInput{Target: host, Port: port})
	if err != nil {
		t.Fatalf("Check() beklenmedik hata döndürdü: %v", err)
	}
	if result.Status != model.SSLStatusInvalid {
		t.Fatalf("Status = %q, want %q (mesaj: %q)", result.Status, model.SSLStatusInvalid, result.Message)
	}
}
