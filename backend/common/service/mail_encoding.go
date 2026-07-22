package service

import "strings"

// base64Alphabet, RFC 4648 standart base64 tablosudur. encoding/base64 yerine
// kodlamayı kendimiz yaptığımız için tabloyu elle tutuyoruz.
const base64Alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

// encodeBase64, verilen byte dizisini 3'lü byte gruplarını 4'lü karaktere
// çevirerek base64'e kodlar; eksik kalan gruplar '=' ile doldurulur.
func encodeBase64(data []byte) string {
	if len(data) == 0 {
		return ""
	}

	var builder strings.Builder
	for i := 0; i < len(data); i += 3 {
		remaining := len(data) - i

		// 3 byte'ı 24 bitlik bir tampona yerleştir (eksikler 0 kalır).
		var chunk uint32
		chunk |= uint32(data[i]) << 16
		if remaining > 1 {
			chunk |= uint32(data[i+1]) << 8
		}
		if remaining > 2 {
			chunk |= uint32(data[i+2])
		}

		// 24 biti dörde bölüp her 6 bitlik parçayı tablodan yaz.
		builder.WriteByte(base64Alphabet[(chunk>>18)&0x3F])
		builder.WriteByte(base64Alphabet[(chunk>>12)&0x3F])
		if remaining > 1 {
			builder.WriteByte(base64Alphabet[(chunk>>6)&0x3F])
		} else {
			builder.WriteByte('=')
		}
		if remaining > 2 {
			builder.WriteByte(base64Alphabet[chunk&0x3F])
		} else {
			builder.WriteByte('=')
		}
	}

	return builder.String()
}

// dotStuff, DATA gövdesinde satır başında tek başına duran "." karakterini ".."
// yapar; böylece gövdedeki bir nokta, mesaj sonunu belirten "." satırıyla
// karışmaz (RFC 5321 §4.5.2).
func dotStuff(body string) string {
	normalized := strings.ReplaceAll(body, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, ".") {
			lines[i] = "." + line
		}
	}
	return strings.Join(lines, "\r\n")
}
