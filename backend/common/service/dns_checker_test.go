package service

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/mirza-simsek/net-scope/backend/common/model"
)

func TestNormalizeDNSRecordType(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{name: "boş girdi varsayılan A olur", raw: "", want: "A"},
		{name: "küçük harf büyük harfe çevrilir", raw: "mx", want: "MX"},
		{name: "boşluklar temizlenir", raw: "  txt ", want: "TXT"},
		{name: "geçersiz kayıt tipi hata döner", raw: "SOA", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeDNSRecordType(tt.raw)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("normalizeDNSRecordType(%q) hata bekleniyordu, nil döndü", tt.raw)
				}
				return
			}

			if err != nil {
				t.Fatalf("normalizeDNSRecordType(%q) beklenmedik hata: %v", tt.raw, err)
			}
			if got != tt.want {
				t.Fatalf("normalizeDNSRecordType(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestClassifyDNSError(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		wantStatus  string
		wantMessage string
	}{
		{
			name:        "bulunamayan kayıt",
			err:         &net.DNSError{IsNotFound: true},
			wantStatus:  model.DNSServerStatusNotFound,
			wantMessage: "kayıt bulunamadı",
		},
		{
			name:        "zaman aşımı",
			err:         &net.DNSError{IsTimeout: true},
			wantStatus:  model.DNSServerStatusError,
			wantMessage: "sunucu zaman aşımına uğradı",
		},
		{
			name:        "diğer hata",
			err:         errors.New("bilinmeyen hata"),
			wantStatus:  model.DNSServerStatusError,
			wantMessage: "sorgu başarısız oldu",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, message := classifyDNSError(tt.err)

			if status != tt.wantStatus {
				t.Fatalf("classifyDNSError() status = %q, want %q", status, tt.wantStatus)
			}
			if message != tt.wantMessage {
				t.Fatalf("classifyDNSError() message = %q, want %q", message, tt.wantMessage)
			}
		})
	}
}

func TestDNSCheckServiceGecersizGirdi(t *testing.T) {
	svc := NewDNSCheckService(2 * time.Second)

	tests := []struct {
		name  string
		input model.DNSCheckInput
	}{
		{name: "boş domain", input: model.DNSCheckInput{Domain: "", RecordType: "A"}},
		{name: "geçersiz kayıt tipi", input: model.DNSCheckInput{Domain: "example.com", RecordType: "SOA"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := svc.Check(context.Background(), tt.input); err == nil {
				t.Fatalf("Check() hata bekleniyordu, nil döndü")
			}
		})
	}
}
