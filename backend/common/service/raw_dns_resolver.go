package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

// DNS kayıt tipleri ve sınıfı (RFC 1035).
const (
	dnsTypeA     uint16 = 1
	dnsTypeCNAME uint16 = 5
	dnsTypeMX    uint16 = 15
	dnsClassIN   uint16 = 1
)

const (
	dnsHeaderLength   = 12
	dnsMaxUDPResponse = 1232
	dnsMaxNameJumps   = 32
	fallbackDNSServer = "8.8.8.8"
)

type dnsAnswer struct {
	Name         string
	Type         uint16
	TTL          uint32
	IP           string
	CNAMETarget  string
	MXPreference uint16
	MXHost       string
}

type dnsResponse struct {
	ID            uint16
	ResponseCode  int
	Truncated     bool
	Authoritative bool
	Answers       []dnsAnswer
}

// rawDNSResolver, DNS sorgusunu hazır çözücü kullanmadan, paketi byte byte
// kendisi kurup UDP 53 üzerinden gönderen ilkel çözücüdür.
type rawDNSResolver struct {
	server  string
	timeout time.Duration
}

func newRawDNSResolver(timeout time.Duration) rawDNSResolver {
	return rawDNSResolver{
		server:  net.JoinHostPort(systemDNSServer(), "53"),
		timeout: timeout,
	}
}

// systemDNSServer, işletim sisteminin kullandığı çözücüyü /etc/resolv.conf
// dosyasını kendimiz okuyarak bulur; bulamazsa 8.8.8.8'e düşer.
func systemDNSServer() string {
	content, err := os.ReadFile("/etc/resolv.conf")
	if err != nil {
		return fallbackDNSServer
	}

	for _, line := range strings.Split(string(content), "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) >= 2 && fields[0] == "nameserver" {
			if ip := net.ParseIP(fields[1]); ip != nil && ip.To4() != nil {
				return fields[1]
			}
		}
	}

	return fallbackDNSServer
}

// query tek bir DNS sorgusu yapar; gönderilen ham paketi, gelen ham paketi ve
// parse edilmiş cevabı döner ki çağıran taraf her byte'ı loglayabilsin.
func (r rawDNSResolver) query(ctx context.Context, name string, qtype uint16) (request []byte, rawResponse []byte, response dnsResponse, err error) {
	id, err := randomDNSID()
	if err != nil {
		return nil, nil, dnsResponse{}, fmt.Errorf("dns sorgu kimliği üretilemedi: %w", err)
	}

	request, err = encodeDNSQuery(id, name, qtype)
	if err != nil {
		return nil, nil, dnsResponse{}, err
	}

	dialer := net.Dialer{Timeout: r.timeout}
	conn, err := dialer.DialContext(ctx, "udp", r.server)
	if err != nil {
		return request, nil, dnsResponse{}, fmt.Errorf("dns çözücüye (%s) ulaşılamadı: %w", r.server, err)
	}
	defer conn.Close()

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	} else {
		_ = conn.SetDeadline(time.Now().Add(r.timeout))
	}

	if _, err = conn.Write(request); err != nil {
		return request, nil, dnsResponse{}, fmt.Errorf("dns sorgusu gönderilemedi: %w", err)
	}

	buffer := make([]byte, dnsMaxUDPResponse)
	n, err := conn.Read(buffer)
	if err != nil {
		return request, nil, dnsResponse{}, fmt.Errorf("dns cevabı alınamadı: %w", err)
	}

	rawResponse = buffer[:n]
	response, err = parseDNSResponse(rawResponse, id)
	return request, rawResponse, response, err
}

// randomDNSID, cevap eşleştirme ve sahte cevap enjeksiyonunu zorlaştırmak için
// 2 byte'lık rastgele sorgu kimliği üretir.
func randomDNSID() (uint16, error) {
	buffer := make([]byte, 2)
	if _, err := rand.Read(buffer); err != nil {
		return 0, err
	}
	return uint16(buffer[0])<<8 | uint16(buffer[1]), nil
}

// encodeDNSQuery, 12 byte header + soru bölümünden oluşan DNS sorgu paketini
// elle kurar. Bayraklardan sadece RD=1 (özyinelemeli çözüm iste) set edilir.
func encodeDNSQuery(id uint16, name string, qtype uint16) ([]byte, error) {
	encodedName, err := encodeDNSName(name)
	if err != nil {
		return nil, err
	}

	packet := make([]byte, 0, dnsHeaderLength+len(encodedName)+4)
	packet = appendUint16(packet, id)
	packet = appendUint16(packet, 0x0100) // QR=0 TC=0 RD=1
	packet = appendUint16(packet, 1)      // QDCOUNT
	packet = appendUint16(packet, 0)      // ANCOUNT
	packet = appendUint16(packet, 0)      // NSCOUNT
	packet = appendUint16(packet, 0)      // ARCOUNT
	packet = append(packet, encodedName...)
	packet = appendUint16(packet, qtype)
	packet = appendUint16(packet, dnsClassIN)
	return packet, nil
}

// encodeDNSName, "xlog.com.tr" ismini label formatına çevirir:
// 04 'xlog' 03 'com' 02 'tr' 00
func encodeDNSName(name string) ([]byte, error) {
	trimmed := strings.TrimSuffix(strings.TrimSpace(name), ".")
	if trimmed == "" {
		return nil, errors.New("dns ismi boş olamaz")
	}
	if len(trimmed) > 253 {
		return nil, errors.New("dns ismi 253 karakterden uzun olamaz")
	}

	encoded := make([]byte, 0, len(trimmed)+2)
	for _, label := range strings.Split(trimmed, ".") {
		if label == "" {
			return nil, errors.New("dns isminde boş label olamaz")
		}
		if len(label) > 63 {
			return nil, errors.New("dns label'ı 63 karakterden uzun olamaz")
		}
		encoded = append(encoded, byte(len(label)))
		encoded = append(encoded, label...)
	}

	return append(encoded, 0), nil
}

// parseDNSResponse, gelen ham paketi parse eder; soru bölümünü atlar ve cevap
// kayıtlarını (A, CNAME, MX) çözer.
func parseDNSResponse(message []byte, expectedID uint16) (dnsResponse, error) {
	if len(message) < dnsHeaderLength {
		return dnsResponse{}, errors.New("dns cevabı 12 byte'lık header'dan kısa")
	}

	response := dnsResponse{ID: readUint16(message, 0)}
	if response.ID != expectedID {
		return dnsResponse{}, fmt.Errorf("dns cevabındaki kimlik (%d) sorgumuzla (%d) eşleşmiyor", response.ID, expectedID)
	}

	flags := readUint16(message, 2)
	if flags&0x8000 == 0 {
		return dnsResponse{}, errors.New("gelen paket bir cevap değil (QR=0)")
	}
	response.Authoritative = flags&0x0400 != 0
	response.Truncated = flags&0x0200 != 0
	response.ResponseCode = int(flags & 0x000F)

	questionCount := int(readUint16(message, 4))
	answerCount := int(readUint16(message, 6))

	offset := dnsHeaderLength
	for i := 0; i < questionCount; i++ {
		_, next, err := decodeDNSName(message, offset)
		if err != nil {
			return dnsResponse{}, err
		}
		offset = next + 4 // QTYPE + QCLASS
	}

	for i := 0; i < answerCount; i++ {
		answer, next, err := decodeDNSAnswer(message, offset)
		if err != nil {
			return dnsResponse{}, err
		}
		response.Answers = append(response.Answers, answer)
		offset = next
	}

	return response, nil
}

func decodeDNSAnswer(message []byte, offset int) (dnsAnswer, int, error) {
	name, offset, err := decodeDNSName(message, offset)
	if err != nil {
		return dnsAnswer{}, 0, err
	}
	if offset+10 > len(message) {
		return dnsAnswer{}, 0, errors.New("dns cevap kaydı beklenmedik şekilde kesildi")
	}

	answer := dnsAnswer{
		Name: name,
		Type: readUint16(message, offset),
		TTL: uint32(message[offset+4])<<24 | uint32(message[offset+5])<<16 |
			uint32(message[offset+6])<<8 | uint32(message[offset+7]),
	}
	dataLength := int(readUint16(message, offset+8))
	dataStart := offset + 10
	dataEnd := dataStart + dataLength
	if dataEnd > len(message) {
		return dnsAnswer{}, 0, errors.New("dns kayıt verisi paketin dışına taşıyor")
	}

	switch answer.Type {
	case dnsTypeA:
		if dataLength != 4 {
			return dnsAnswer{}, 0, errors.New("A kaydı 4 byte olmalıdır")
		}
		answer.IP = fmt.Sprintf("%d.%d.%d.%d",
			message[dataStart], message[dataStart+1], message[dataStart+2], message[dataStart+3])
	case dnsTypeCNAME:
		target, _, err := decodeDNSName(message, dataStart)
		if err != nil {
			return dnsAnswer{}, 0, err
		}
		answer.CNAMETarget = target
	case dnsTypeMX:
		if dataLength < 3 {
			return dnsAnswer{}, 0, errors.New("MX kaydı en az 3 byte olmalıdır")
		}
		answer.MXPreference = readUint16(message, dataStart)
		host, _, err := decodeDNSName(message, dataStart+2)
		if err != nil {
			return dnsAnswer{}, 0, err
		}
		answer.MXHost = host
	}

	return answer, dataEnd, nil
}

// decodeDNSName, label zincirini okur; 0xC0 ile başlayan 2 byte'lık sıkıştırma
// pointer'larını ("ismin devamı şu offset'te") takip eder. Dönen ikinci değer,
// ismin ilk geçtiği yerden sonra parse'a devam edilecek offset'tir.
func decodeDNSName(message []byte, offset int) (string, int, error) {
	var labels []string
	resumeAt := -1
	jumps := 0

	for {
		if offset >= len(message) {
			return "", 0, errors.New("dns ismi paketin dışına taşıyor")
		}

		length := message[offset]
		switch {
		case length == 0:
			if resumeAt == -1 {
				resumeAt = offset + 1
			}
			return strings.Join(labels, "."), resumeAt, nil

		case length&0xC0 == 0xC0:
			if offset+1 >= len(message) {
				return "", 0, errors.New("dns sıkıştırma pointer'ı yarım kalmış")
			}
			if resumeAt == -1 {
				resumeAt = offset + 2
			}
			jumps++
			if jumps > dnsMaxNameJumps {
				return "", 0, errors.New("dns isim sıkıştırmasında döngü tespit edildi")
			}
			offset = int(length&0x3F)<<8 | int(message[offset+1])

		case length&0xC0 != 0:
			return "", 0, errors.New("dns isminde geçersiz label türü")

		default:
			end := offset + 1 + int(length)
			if end > len(message) {
				return "", 0, errors.New("dns label'ı paketin dışına taşıyor")
			}
			labels = append(labels, string(message[offset+1:end]))
			offset = end
		}
	}
}

func appendUint16(packet []byte, value uint16) []byte {
	return append(packet, byte(value>>8), byte(value))
}

func readUint16(message []byte, offset int) uint16 {
	return uint16(message[offset])<<8 | uint16(message[offset+1])
}
