package service

import "testing"

func TestNormalizeTarget(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "boş girdi", input: "   ", wantErr: true},
		{name: "sade IP", input: "192.168.1.1", want: "192.168.1.1"},
		{name: "sade hostname", input: "example.com", want: "example.com"},
		{name: "şemalı URL", input: "http://example.com", want: "example.com"},
		{name: "path içeren URL", input: "https://example.com/status", want: "example.com"},
		{name: "şemasız ama path içeren girdi", input: "example.com/status", wantErr: true},
		{name: "geçersiz URL (hostname yok)", input: "http://", wantErr: true},
		{name: "host:port formatı", input: "192.168.1.1:8080", want: "192.168.1.1"},
		{name: "köşeli parantezli IPv6", input: "[::1]", want: "::1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeTarget(tt.input)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("normalizeTarget(%q) hata bekleniyordu, hata gelmedi (sonuç: %q)", tt.input, got)
				}
				return
			}

			if err != nil {
				t.Fatalf("normalizeTarget(%q) beklenmedik hata: %v", tt.input, err)
			}
			if got != tt.want {
				t.Fatalf("normalizeTarget(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
