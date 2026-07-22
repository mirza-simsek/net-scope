package service

import "testing"

func TestEncodeBase64(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "boş girdi boş döner", input: "", expected: ""},
		{name: "tek byte iki dolgu", input: "M", expected: "TQ=="},
		{name: "iki byte tek dolgu", input: "Ma", expected: "TWE="},
		{name: "üç byte dolgusuz", input: "Man", expected: "TWFu"},
		{name: "AUTH LOGIN kullanıcı adı", input: "mrzsmsk@gmail.com", expected: "bXJ6c21za0BnbWFpbC5jb20="},
		{name: "Username istemi", input: "Username:", expected: "VXNlcm5hbWU6"},
		{name: "Password istemi", input: "Password:", expected: "UGFzc3dvcmQ6"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := encodeBase64([]byte(tt.input)); got != tt.expected {
				t.Fatalf("beklenen %q, dönen %q", tt.expected, got)
			}
		})
	}
}

func TestDotStuff(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "satır başındaki nokta ikilenir",
			input:    ".gizli satır",
			expected: "..gizli satır",
		},
		{
			name:     "sadece nokta içeren satır ikilenir",
			input:    "önce\n.\nsonra",
			expected: "önce\r\n..\r\nsonra",
		},
		{
			name:     "ortadaki nokta değişmez",
			input:    "www.example.com",
			expected: "www.example.com",
		},
		{
			name:     "çok satırlı gövde CRLF ile birleşir",
			input:    "birinci\nikinci",
			expected: "birinci\r\nikinci",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := dotStuff(tt.input); got != tt.expected {
				t.Fatalf("beklenen %q, dönen %q", tt.expected, got)
			}
		})
	}
}

func TestBuildRFC5322Message(t *testing.T) {
	t.Run("başlıklar ve gövde boş satırla ayrılır", func(t *testing.T) {
		message := buildRFC5322Message("mrzsmsk@gmail.com", "info@xlog.com.tr", "Test", "gövde", "abc@gmail.com")

		mustContain := []string{
			"From: <mrzsmsk@gmail.com>\r\n",
			"To: <info@xlog.com.tr>\r\n",
			"Subject: Test\r\n",
			"Message-ID: <abc@gmail.com>\r\n",
			"Content-Type: text/plain; charset=utf-8\r\n",
			"\r\n\r\ngövde",
		}
		for _, part := range mustContain {
			if !contains(message, part) {
				t.Fatalf("mesaj %q içermiyor:\n%s", part, message)
			}
		}
	})

	t.Run("türkçe konu RFC 2047 ile kodlanır", func(t *testing.T) {
		message := buildRFC5322Message("a@b.com", "c@d.com", "Merhaba Dünya", "x", "id@b.com")
		if !contains(message, "Subject: =?UTF-8?B?") {
			t.Fatalf("türkçe konu encoded-word ile kodlanmalıydı:\n%s", message)
		}
	})
}

func TestEncodeHeaderValue(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "saf ascii değişmez", input: "Hello", expected: "Hello"},
		{name: "türkçe karakter kodlanır", input: "Selam Dünya", expected: "=?UTF-8?B?" + encodeBase64([]byte("Selam Dünya")) + "?="},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := encodeHeaderValue(tt.input); got != tt.expected {
				t.Fatalf("beklenen %q, dönen %q", tt.expected, got)
			}
		})
	}
}

func TestDomainOf(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "normal adres", input: "info@xlog.com.tr", expected: "xlog.com.tr"},
		{name: "büyük harf küçültülür", input: "Info@XLOG.com.TR", expected: "xlog.com.tr"},
		{name: "@ yoksa boş döner", input: "geçersiz", expected: ""},
		{name: "@ sonda ise boş döner", input: "kullanici@", expected: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := domainOf(tt.input); got != tt.expected {
				t.Fatalf("beklenen %q, dönen %q", tt.expected, got)
			}
		})
	}
}

func contains(haystack, needle string) bool {
	return len(haystack) >= len(needle) && indexOf(haystack, needle) >= 0
}

func indexOf(haystack, needle string) int {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}
