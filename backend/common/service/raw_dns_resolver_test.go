package service

import (
	"bytes"
	"testing"
)

func TestEncodeDNSName(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []byte
		wantErr  bool
	}{
		{
			name:     "xlog.com.tr label formatına çevrilir",
			input:    "xlog.com.tr",
			expected: []byte{4, 'x', 'l', 'o', 'g', 3, 'c', 'o', 'm', 2, 't', 'r', 0},
		},
		{
			name:     "sondaki nokta yok sayılır",
			input:    "xlog.com.tr.",
			expected: []byte{4, 'x', 'l', 'o', 'g', 3, 'c', 'o', 'm', 2, 't', 'r', 0},
		},
		{
			name:    "boş isim hata döner",
			input:   "   ",
			wantErr: true,
		},
		{
			name:    "boş label hata döner",
			input:   "xlog..tr",
			wantErr: true,
		},
		{
			name:    "63 karakterden uzun label hata döner",
			input:   "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.com",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := encodeDNSName(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("hata bekleniyordu, nil döndü")
				}
				return
			}
			if err != nil {
				t.Fatalf("beklenmeyen hata: %v", err)
			}
			if !bytes.Equal(encoded, tt.expected) {
				t.Fatalf("beklenen %v, dönen %v", tt.expected, encoded)
			}
		})
	}
}

func TestEncodeDNSQuery(t *testing.T) {
	t.Run("MX sorgusu header ve soru bölümüyle kurulur", func(t *testing.T) {
		packet, err := encodeDNSQuery(0xABCD, "xlog.com.tr", dnsTypeMX)
		if err != nil {
			t.Fatalf("beklenmeyen hata: %v", err)
		}

		expected := []byte{
			0xAB, 0xCD, // ID
			0x01, 0x00, // bayraklar: RD=1
			0x00, 0x01, // QDCOUNT
			0x00, 0x00, // ANCOUNT
			0x00, 0x00, // NSCOUNT
			0x00, 0x00, // ARCOUNT
			4, 'x', 'l', 'o', 'g', 3, 'c', 'o', 'm', 2, 't', 'r', 0,
			0x00, 0x0F, // QTYPE=MX
			0x00, 0x01, // QCLASS=IN
		}
		if !bytes.Equal(packet, expected) {
			t.Fatalf("beklenen %v, dönen %v", expected, packet)
		}
	})

	t.Run("geçersiz isim hata döner", func(t *testing.T) {
		if _, err := encodeDNSQuery(1, "", dnsTypeA); err == nil {
			t.Fatal("hata bekleniyordu, nil döndü")
		}
	})
}

func TestDecodeDNSName(t *testing.T) {
	tests := []struct {
		name         string
		message      []byte
		offset       int
		expectedName string
		expectedNext int
		wantErr      bool
	}{
		{
			name:         "düz isim çözülür",
			message:      []byte{4, 'x', 'l', 'o', 'g', 3, 'c', 'o', 'm', 2, 't', 'r', 0},
			offset:       0,
			expectedName: "xlog.com.tr",
			expectedNext: 13,
		},
		{
			name: "0xC0 pointer'ı takip edilir",
			// offset 0: "com.tr", offset 8: "xlog" + pointer→0
			message:      []byte{3, 'c', 'o', 'm', 2, 't', 'r', 0, 4, 'x', 'l', 'o', 'g', 0xC0, 0x00},
			offset:       8,
			expectedName: "xlog.com.tr",
			expectedNext: 15,
		},
		{
			name:    "kendine dönen pointer döngü hatası verir",
			message: []byte{0xC0, 0x00},
			offset:  0,
			wantErr: true,
		},
		{
			name:    "paketin dışına taşan label hata verir",
			message: []byte{9, 'x', 'l', 'o', 'g'},
			offset:  0,
			wantErr: true,
		},
		{
			name:    "yarım kalan pointer hata verir",
			message: []byte{0xC0},
			offset:  0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			decoded, next, err := decodeDNSName(tt.message, tt.offset)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("hata bekleniyordu, nil döndü")
				}
				return
			}
			if err != nil {
				t.Fatalf("beklenmeyen hata: %v", err)
			}
			if decoded != tt.expectedName {
				t.Fatalf("beklenen isim %q, dönen %q", tt.expectedName, decoded)
			}
			if next != tt.expectedNext {
				t.Fatalf("beklenen offset %d, dönen %d", tt.expectedNext, next)
			}
		})
	}
}

// buildDNSResponse testler için elle cevap paketi kurar:
// header + soru (xlog.com.tr MX) + verilen cevap kayıtları.
func buildTestDNSResponse(id uint16, flags uint16, answers [][]byte) []byte {
	packet := []byte{
		byte(id >> 8), byte(id),
		byte(flags >> 8), byte(flags),
		0x00, 0x01, // QDCOUNT
		0x00, byte(len(answers)), // ANCOUNT
		0x00, 0x00,
		0x00, 0x00,
	}
	packet = append(packet, 4, 'x', 'l', 'o', 'g', 3, 'c', 'o', 'm', 2, 't', 'r', 0)
	packet = append(packet, 0x00, 0x0F, 0x00, 0x01)
	for _, answer := range answers {
		packet = append(packet, answer...)
	}
	return packet
}

func TestParseDNSResponse(t *testing.T) {
	// Soru bölümündeki isim offset 12'de başlar; cevaplar 0xC00C ile ona işaret eder.
	mxAnswer := []byte{
		0xC0, 0x0C, // isim: pointer → offset 12 (xlog.com.tr)
		0x00, 0x0F, // TYPE=MX
		0x00, 0x01, // CLASS=IN
		0x00, 0x00, 0x0E, 0x10, // TTL=3600
		0x00, 0x13, // RDLENGTH=19
		0x00, 0x05, // preference=5
		7, 'm', 'a', 'i', 'l', 'g', 'w', '2', 6, 'a', 'r', 'j', 'e', 't', 'a', 0xC0, 0x11, // mailgw2.arjeta.<com.tr>
	}
	aAnswer := []byte{
		0xC0, 0x0C,
		0x00, 0x01, // TYPE=A
		0x00, 0x01,
		0x00, 0x00, 0x00, 0x3C, // TTL=60
		0x00, 0x04,
		192, 0, 2, 10,
	}

	t.Run("MX cevabı isim sıkıştırmasıyla çözülür", func(t *testing.T) {
		message := buildTestDNSResponse(0x1234, 0x8180, [][]byte{mxAnswer})
		response, err := parseDNSResponse(message, 0x1234)
		if err != nil {
			t.Fatalf("beklenmeyen hata: %v", err)
		}
		if len(response.Answers) != 1 {
			t.Fatalf("1 cevap bekleniyordu, %d döndü", len(response.Answers))
		}
		answer := response.Answers[0]
		if answer.Name != "xlog.com.tr" {
			t.Fatalf("beklenen isim xlog.com.tr, dönen %q", answer.Name)
		}
		if answer.MXPreference != 5 {
			t.Fatalf("beklenen öncelik 5, dönen %d", answer.MXPreference)
		}
		if answer.MXHost != "mailgw2.arjeta.com.tr" {
			t.Fatalf("beklenen MX host mailgw2.arjeta.com.tr, dönen %q", answer.MXHost)
		}
	})

	t.Run("A cevabı IP adresine çevrilir", func(t *testing.T) {
		message := buildTestDNSResponse(0x0001, 0x8180, [][]byte{aAnswer})
		response, err := parseDNSResponse(message, 0x0001)
		if err != nil {
			t.Fatalf("beklenmeyen hata: %v", err)
		}
		if response.Answers[0].IP != "192.0.2.10" {
			t.Fatalf("beklenen IP 192.0.2.10, dönen %q", response.Answers[0].IP)
		}
	})

	t.Run("kimlik uyuşmazlığı hata döner", func(t *testing.T) {
		message := buildTestDNSResponse(0x1111, 0x8180, nil)
		if _, err := parseDNSResponse(message, 0x2222); err == nil {
			t.Fatal("hata bekleniyordu, nil döndü")
		}
	})

	t.Run("QR=0 olan paket cevap sayılmaz", func(t *testing.T) {
		message := buildTestDNSResponse(0x1111, 0x0100, nil)
		if _, err := parseDNSResponse(message, 0x1111); err == nil {
			t.Fatal("hata bekleniyordu, nil döndü")
		}
	})

	t.Run("NXDOMAIN cevap kodu parse edilir", func(t *testing.T) {
		message := buildTestDNSResponse(0x1111, 0x8183, nil)
		response, err := parseDNSResponse(message, 0x1111)
		if err != nil {
			t.Fatalf("beklenmeyen hata: %v", err)
		}
		if response.ResponseCode != 3 {
			t.Fatalf("beklenen cevap kodu 3, dönen %d", response.ResponseCode)
		}
	})

	t.Run("12 byte'tan kısa paket hata döner", func(t *testing.T) {
		if _, err := parseDNSResponse([]byte{0x00, 0x01}, 1); err == nil {
			t.Fatal("hata bekleniyordu, nil döndü")
		}
	})
}
