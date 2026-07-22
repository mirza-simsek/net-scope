package service

import (
	"slices"
	"testing"
)

func TestParseWhoisResponse(t *testing.T) {
	verisignRaw := `Domain Name: EXAMPLE.COM
Registry Domain ID: 2336799_DOMAIN_COM-VRSN
Registrar WHOIS Server: whois.iana.org
Registrar URL: http://res-dom.iana.org
Updated Date: 2024-08-14T07:01:34Z
Creation Date: 1995-08-14T04:00:00Z
Registry Expiry Date: 2025-08-13T04:00:00Z
Registrar: RESERVED-Internet Assigned Numbers Authority
Domain Status: clientDeleteProhibited https://icann.org/epp#clientDeleteProhibited
Domain Status: clientTransferProhibited https://icann.org/epp#clientTransferProhibited
Domain Status: clientTransferProhibited https://icann.org/epp#clientTransferProhibited
Name Server: A.IANA-SERVERS.NET
Name Server: B.IANA-SERVERS.NET
`

	ripeRaw := `domain:        example.ru
nserver:       ns1.example.ru. 192.0.2.1
nserver:       ns2.example.ru.
state:         REGISTERED, DELEGATED, VERIFIED
registrar:     EXAMPLE-RU
created:       2001-03-22T12:00:00Z
paid-till:     2026-03-22T12:00:00Z
`

	tests := []struct {
		name            string
		raw             string
		wantRegistrar   string
		wantCreatedAt   string
		wantExpiresAt   string
		wantUpdatedAt   string
		wantNameServers []string
		wantStatus      []string
	}{
		{
			name:            "verisign formatı ayrıştırılır",
			raw:             verisignRaw,
			wantRegistrar:   "RESERVED-Internet Assigned Numbers Authority",
			wantCreatedAt:   "1995-08-14T04:00:00Z",
			wantExpiresAt:   "2025-08-13T04:00:00Z",
			wantUpdatedAt:   "2024-08-14T07:01:34Z",
			wantNameServers: []string{"a.iana-servers.net", "b.iana-servers.net"},
			wantStatus:      []string{"clientDeleteProhibited", "clientTransferProhibited"},
		},
		{
			name:            "ripe formatı ayrıştırılır",
			raw:             ripeRaw,
			wantRegistrar:   "EXAMPLE-RU",
			wantCreatedAt:   "2001-03-22T12:00:00Z",
			wantExpiresAt:   "2026-03-22T12:00:00Z",
			wantUpdatedAt:   "",
			wantNameServers: []string{"ns1.example.ru.", "ns2.example.ru."},
			wantStatus:      []string{"REGISTERED, DELEGATED, VERIFIED"},
		},
		{
			name:       "parantezli status url'si temizlenir",
			raw:        "Domain Status: clientUpdateProhibited (https://www.icann.org/epp#clientUpdateProhibited)\n",
			wantStatus: []string{"clientUpdateProhibited"},
		},
		{
			name: "eşleşmeyen alanlar boş kalır",
			raw:  "Domain Name: EXAMPLE.COM\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseWhoisResponse(tt.raw)

			if got.Registrar != tt.wantRegistrar {
				t.Errorf("Registrar = %q, want %q", got.Registrar, tt.wantRegistrar)
			}
			if got.CreatedAt != tt.wantCreatedAt {
				t.Errorf("CreatedAt = %q, want %q", got.CreatedAt, tt.wantCreatedAt)
			}
			if got.ExpiresAt != tt.wantExpiresAt {
				t.Errorf("ExpiresAt = %q, want %q", got.ExpiresAt, tt.wantExpiresAt)
			}
			if got.UpdatedAt != tt.wantUpdatedAt {
				t.Errorf("UpdatedAt = %q, want %q", got.UpdatedAt, tt.wantUpdatedAt)
			}
			if !slices.Equal(got.NameServers, tt.wantNameServers) {
				t.Errorf("NameServers = %v, want %v", got.NameServers, tt.wantNameServers)
			}
			if !slices.Equal(got.Status, tt.wantStatus) {
				t.Errorf("Status = %v, want %v", got.Status, tt.wantStatus)
			}
		})
	}
}

func TestParseRDAPResponse(t *testing.T) {
	rdapBody := `{
  "ldhName": "golang.dev",
  "status": ["client transfer prohibited", "client transfer prohibited"],
  "events": [
    {"eventAction": "registration", "eventDate": "2018-10-15T17:56:22Z"},
    {"eventAction": "expiration", "eventDate": "2026-10-15T17:56:22Z"},
    {"eventAction": "last changed", "eventDate": "2025-09-13T18:14:22Z"}
  ],
  "nameservers": [
    {"ldhName": "NS1.GOOGLEDOMAINS.COM"},
    {"ldhName": "NS2.GOOGLEDOMAINS.COM"}
  ],
  "entities": [
    {"roles": ["technical"], "vcardArray": ["vcard", [["fn", {}, "text", "Teknik Kişi"]]]},
    {"roles": ["registrar"], "vcardArray": ["vcard", [["version", {}, "text", "4.0"], ["fn", {}, "text", "MarkMonitor Inc."]]]}
  ]
}`

	t.Run("rdap cevabı ayrıştırılır", func(t *testing.T) {
		got, err := parseRDAPResponse([]byte(rdapBody))
		if err != nil {
			t.Fatalf("parseRDAPResponse beklenmedik hata: %v", err)
		}

		if got.Registrar != "MarkMonitor Inc." {
			t.Errorf("Registrar = %q, want %q", got.Registrar, "MarkMonitor Inc.")
		}
		if got.CreatedAt != "2018-10-15T17:56:22Z" {
			t.Errorf("CreatedAt = %q, want %q", got.CreatedAt, "2018-10-15T17:56:22Z")
		}
		if got.ExpiresAt != "2026-10-15T17:56:22Z" {
			t.Errorf("ExpiresAt = %q, want %q", got.ExpiresAt, "2026-10-15T17:56:22Z")
		}
		if got.UpdatedAt != "2025-09-13T18:14:22Z" {
			t.Errorf("UpdatedAt = %q, want %q", got.UpdatedAt, "2025-09-13T18:14:22Z")
		}
		if !slices.Equal(got.NameServers, []string{"ns1.googledomains.com", "ns2.googledomains.com"}) {
			t.Errorf("NameServers = %v", got.NameServers)
		}
		if !slices.Equal(got.Status, []string{"client transfer prohibited"}) {
			t.Errorf("Status = %v", got.Status)
		}
	})

	t.Run("geçersiz json hata döner", func(t *testing.T) {
		if _, err := parseRDAPResponse([]byte("bozuk")); err == nil {
			t.Fatal("parseRDAPResponse hata bekleniyordu, nil döndü")
		}
	})
}

func TestRegistrableDomain(t *testing.T) {
	tests := []struct {
		name string
		host string
		want string
	}{
		{name: "subdomain ana domaine indirgenir", host: "tr.tradingview.com", want: "tradingview.com"},
		{name: "www öneki atılır", host: "www.whois.com", want: "whois.com"},
		{name: "çok parçalı uzantı korunur", host: "example.com.tr", want: "example.com.tr"},
		{name: "çok parçalı uzantıda subdomain indirgenir", host: "sub.example.com.tr", want: "example.com.tr"},
		{name: "ana domain olduğu gibi kalır", host: "tradingview.com", want: "tradingview.com"},
		{name: "public suffix çözülemezse girdi korunur", host: "com", want: "com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := registrableDomain(tt.host)
			if got != tt.want {
				t.Fatalf("registrableDomain(%q) = %q, want %q", tt.host, got, tt.want)
			}
		})
	}
}

func TestIsWhoisNotFound(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want bool
	}{
		{name: "verisign no match kaydı", raw: `No match for domain "OLMAYAN.COM".`, want: true},
		{name: "nic.tr bulunamadı kaydı", raw: "No match found for olmayan.com.tr\n", want: true},
		{name: "dolu kayıt bulunamadı sayılmaz", raw: "Registrar: Example Inc.\nCreation Date: 2001-01-01\n", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isWhoisNotFound(tt.raw, parseWhoisResponse(tt.raw))
			if got != tt.want {
				t.Fatalf("isWhoisNotFound = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFirstWhoisValue(t *testing.T) {
	ianaRaw := `% IANA WHOIS server
% for more information on IANA, visit http://www.iana.org

refer:        whois.verisign-grs.com

domain:       COM
`

	tests := []struct {
		name string
		raw  string
		keys []string
		want string
	}{
		{name: "iana refer satırı bulunur", raw: ianaRaw, keys: []string{"refer"}, want: "whois.verisign-grs.com"},
		{name: "anahtar büyük küçük harf duyarsızdır", raw: "REFER: whois.example.org\n", keys: []string{"refer"}, want: "whois.example.org"},
		{name: "eşleşme yoksa boş döner", raw: ianaRaw, keys: []string{"Registrar WHOIS Server"}, want: ""},
		{name: "değeri boş satır atlanır", raw: "refer:\nrefer: whois.example.org\n", keys: []string{"refer"}, want: "whois.example.org"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := firstWhoisValue(tt.raw, tt.keys...)
			if got != tt.want {
				t.Fatalf("firstWhoisValue = %q, want %q", got, tt.want)
			}
		})
	}
}
