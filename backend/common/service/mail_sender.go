package service

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/mirza-simsek/net-scope/backend/common/model"
)

const (
	mailDialTimeout = 15 * time.Second
	mailIOTimeout   = 30 * time.Second
	mailMaxLineSize = 8192

	// directDeliveryPort, sunucudan sunucuya (MTA-to-MTA) teslimatın standart
	// portudur; alıcının MX'ine her zaman bununla bağlanılır.
	directDeliveryPort = 25
)

type IMailSenderService interface {
	Send(ctx context.Context, input model.MailSendInput, onEvent func(model.MailLogEvent)) (model.MailSendResult, error)
}

type MailSenderService struct {
	fromAddress string
	resolver    rawDNSResolver
	capturer    mailCapturer
}

// mailCapturer, gönderim sırasında eşzamanlı paket yakalamayı başlatan
// opsiyonel bağımlılıktır. nil ise yakalama aşaması atlanır.
type mailCapturer interface {
	CaptureDuring(ctx context.Context, host string, port int, onEvent func(model.MailLogEvent))
}

func NewMailSenderService(fromAddress string, dnsTimeout time.Duration, capturer mailCapturer) MailSenderService {
	return MailSenderService{
		fromAddress: fromAddress,
		resolver:    newRawDNSResolver(dnsTimeout),
		capturer:    capturer,
	}
}

// smtpConn, açık TCP (ya da TLS'e yükseltilmiş) bağlantı üzerinde SMTP
// satırlarını okuyup yazan ilkel sarmalayıcıdır. Okuma byte byte yapılır ki
// STARTTLS anında satırdan fazlasını okuyup TLS el sıkışmasına ait byte'ları
// yanlışlıkla plaintext tarafta yutmayalım.
type smtpConn struct {
	conn net.Conn
}

func (c *smtpConn) writeLine(line string) error {
	_ = c.conn.SetWriteDeadline(time.Now().Add(mailIOTimeout))
	_, err := c.conn.Write([]byte(line + "\r\n"))
	return err
}

func (c *smtpConn) writeRaw(data string) error {
	_ = c.conn.SetWriteDeadline(time.Now().Add(mailIOTimeout))
	_, err := c.conn.Write([]byte(data))
	return err
}

// readLine, CRLF ile biten tek bir satırı byte byte okur (sondaki \r\n atılır).
func (c *smtpConn) readLine() (string, error) {
	_ = c.conn.SetReadDeadline(time.Now().Add(mailIOTimeout))
	buffer := make([]byte, 0, 128)
	single := make([]byte, 1)

	for {
		n, err := c.conn.Read(single)
		if n > 0 {
			b := single[0]
			if b == '\n' {
				return strings.TrimSuffix(string(buffer), "\r"), nil
			}
			buffer = append(buffer, b)
			if len(buffer) > mailMaxLineSize {
				return "", errors.New("smtp satırı beklenenden uzun")
			}
		}
		if err != nil {
			return "", err
		}
	}
}

// readReply, çok satırlı SMTP cevabını okur: "250-" ile başlayan satırlar devam
// eder, "250 " (kod + boşluk) ile başlayan satır cevabı kapatır. Cevap kodunu,
// tüm satırları ve ham metni döner.
func (c *smtpConn) readReply() (code int, lines []string, raw string, err error) {
	var rawLines []string
	for {
		line, readErr := c.readLine()
		if readErr != nil {
			return 0, nil, strings.Join(rawLines, "\n"), readErr
		}
		rawLines = append(rawLines, line)

		if len(line) < 3 {
			return 0, nil, strings.Join(rawLines, "\n"), fmt.Errorf("geçersiz smtp cevabı: %q", line)
		}
		parsedCode, convErr := strconv.Atoi(line[:3])
		if convErr != nil {
			return 0, nil, strings.Join(rawLines, "\n"), fmt.Errorf("smtp cevap kodu okunamadı: %q", line)
		}
		code = parsedCode
		if len(line) > 3 {
			lines = append(lines, line[4:])
		} else {
			lines = append(lines, "")
		}

		// 4. karakter '-' ise cevap devam ediyor; boşluk (ya da satır 3 karakter)
		// ise son satırdır.
		if len(line) == 3 || line[3] == ' ' {
			return code, lines, strings.Join(rawLines, "\n"), nil
		}
	}
}

func (s MailSenderService) Send(ctx context.Context, input model.MailSendInput, onEvent func(model.MailLogEvent)) (model.MailSendResult, error) {
	if strings.TrimSpace(s.fromAddress) == "" {
		return model.MailSendResult{}, errors.New("SMTP_FROM ortam değişkeni tanımlı değil")
	}

	emit := func(stage, layer, direction, line, description string) {
		onEvent(model.MailLogEvent{
			Timestamp:   time.Now(),
			Stage:       stage,
			Layer:       layer,
			Direction:   direction,
			Line:        line,
			Description: description,
		})
	}

	start := time.Now()
	result := model.MailSendResult{To: input.To}

	// --- Faz 1: DNS — alıcının nihai teslimat sunucusunu (MX) öğren ---
	var mxHost string
	if input.MXHost != "" {
		mxHost = input.MXHost
		emit(model.MailStageDNS, model.MailLayerInfo, model.MailDirectionInfo, "",
			fmt.Sprintf("MX çözümlemesi atlandı: teslimat sunucusu elle verildi (%s). DNS'e sorulmadan doğrudan bu sunucuya bağlanılacak.", mxHost))
	} else {
		recipientDomain := domainOf(input.To)
		emit(model.MailStageDNS, model.MailLayerInfo, model.MailDirectionInfo, "",
			fmt.Sprintf("Alıcı alan adı: %s — bu alanın postasını hangi sunucunun aldığını (MX kaydı) UDP 53 üzerinden kendi kurduğumuz DNS paketiyle soruyoruz.", recipientDomain))
		mxHost = s.resolveMX(ctx, recipientDomain, emit)
	}
	result.MXHost = mxHost
	if mxHost == "" {
		emit(model.MailStageDNS, model.MailLayerDNS, model.MailDirectionError, "",
			"MX kaydı bulunamadığı için alıcının sunucusuna doğrudan bağlanılamıyor.")
		return result, errors.New("alıcı alan adı için MX kaydı bulunamadı")
	}

	// --- Faz 3.5: Eşzamanlı paket yakalama (varsa) ---
	if s.capturer != nil {
		captureCtx, cancelCapture := context.WithCancel(ctx)
		defer cancelCapture()
		s.capturer.CaptureDuring(captureCtx, mxHost, directDeliveryPort, onEvent)
	} else {
		emit(model.MailStageCapture, model.MailLayerPcap, model.MailDirectionInfo, "",
			"Paket yakalama devrede değil (BPF erişimi yok veya kapalı); gönderim akışı etkilenmez.")
	}

	// --- Faz 2: TCP üçlü el sıkışma — relay yok, doğrudan alıcının MX'ine bağlanıyoruz ---
	address := net.JoinHostPort(mxHost, strconv.Itoa(directDeliveryPort))
	emit(model.MailStageTCP, model.MailLayerTCP, model.MailDirectionInfo, "",
		fmt.Sprintf("%s adresine (alıcının MX sunucusu) doğrudan TCP bağlantısı açılıyor. Kernel üçlü el sıkışmayı (SYN → SYN-ACK → ACK) yürütecek.", address))

	dialer := net.Dialer{Timeout: mailDialTimeout}
	rawConn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		emit(model.MailStageTCP, model.MailLayerTCP, model.MailDirectionError, "", fmt.Sprintf("TCP bağlantısı kurulamadı: %v", err))
		return result, fmt.Errorf("smtp sunucusuna bağlanılamadı: %w", err)
	}
	defer rawConn.Close()

	local := rawConn.LocalAddr().String()
	remote := rawConn.RemoteAddr().String()
	emit(model.MailStageTCP, model.MailLayerTCP, model.MailDirectionInfo, "",
		fmt.Sprintf("TCP bağlantısı kuruldu (ESTABLISHED). Yerel uç: %s, uzak uç: %s. Artık güvenilir bir byte borusu var.", local, remote))

	sc := &smtpConn{conn: rawConn}

	// --- Faz: Selamlaşma — önce sunucu konuşur ---
	if _, err := s.expect(sc, model.MailStageGreeting, model.MailLayerSMTP, 220, emit); err != nil {
		return result, err
	}
	emit(model.MailStageGreeting, model.MailLayerInfo, model.MailDirectionInfo, "",
		"Kural gereği bağlantı kurulunca önce sunucu 220 ile 'hazırım' der; istemci susup bunu bekler.")

	ehloName := localHostname()

	// --- İlk EHLO ---
	if err := sc.writeLine("EHLO " + ehloName); err != nil {
		return result, err
	}
	emit(model.MailStageGreeting, model.MailLayerSMTP, model.MailDirectionClient, "EHLO "+ehloName,
		"Kendimizi tanıtıyoruz ve sunucunun yetenek listesini (ESMTP eklentileri) istiyoruz.")
	capabilities, err := s.expect(sc, model.MailStageGreeting, model.MailLayerSMTP, 250, emit)
	if err != nil {
		return result, err
	}

	// --- STARTTLS — port 25'te fırsatçıdır (opportunistic): sunucu teklif
	// etmiyorsa akış durmaz, düz metinle devam edilir. ---
	if hasCapability(capabilities, "STARTTLS") {
		if err := sc.writeLine("STARTTLS"); err != nil {
			return result, err
		}
		emit(model.MailStageTLS, model.MailLayerSMTP, model.MailDirectionClient, "STARTTLS",
			"Sunucu STARTTLS'i teklif etti; aynı TCP borusunu şifreli oturuma yükseltiyoruz.")
		if _, err := s.expect(sc, model.MailStageTLS, model.MailLayerSMTP, 220, emit); err != nil {
			return result, err
		}

		emit(model.MailStageTLS, model.MailLayerTLS, model.MailDirectionInfo, "",
			"TLS el sıkışması başlıyor (ClientHello → ServerHello + sertifika zinciri → ECDHE anahtar türetimi → Finished). Sertifika işletim sistemindeki kök otoritelere kadar doğrulanır.")

		tlsConn := tls.Client(rawConn, &tls.Config{ServerName: mxHost, MinVersion: tls.VersionTLS12})
		if err := tlsConn.HandshakeContext(ctx); err != nil {
			emit(model.MailStageTLS, model.MailLayerTLS, model.MailDirectionError, "", fmt.Sprintf("TLS el sıkışması başarısız: %v", err))
			return result, fmt.Errorf("tls el sıkışması başarısız: %w", err)
		}
		state := tlsConn.ConnectionState()
		emit(model.MailStageTLS, model.MailLayerTLS, model.MailDirectionInfo, "",
			fmt.Sprintf("TLS kuruldu: %s, şifre takımı 0x%04X. Bu andan sonra borudaki her byte AES ile hem şifreli hem mühürlü (AEAD).",
				tlsVersionName(state.Version), state.CipherSuite))
		if len(state.PeerCertificates) > 0 {
			cert := state.PeerCertificates[0]
			emit(model.MailStageTLS, model.MailLayerTLS, model.MailDirectionInfo, "",
				fmt.Sprintf("Sunucu sertifikası: konu=%q, veren=%q, geçerlilik %s → %s.",
					cert.Subject.CommonName, cert.Issuer.CommonName,
					cert.NotBefore.Format("2006-01-02"), cert.NotAfter.Format("2006-01-02")))
		}
		sc.conn = tlsConn

		// --- TLS sonrası EHLO (protokol sıfırlanır) ---
		if err := sc.writeLine("EHLO " + ehloName); err != nil {
			return result, err
		}
		emit(model.MailStageTLS, model.MailLayerSMTP, model.MailDirectionClient, "EHLO "+ehloName,
			"TLS sonrası protokol sıfırlandı; EHLO'yu tekrar gönderiyoruz.")
		if _, err := s.expect(sc, model.MailStageTLS, model.MailLayerSMTP, 250, emit); err != nil {
			return result, err
		}
	} else {
		emit(model.MailStageTLS, model.MailLayerInfo, model.MailDirectionInfo, "",
			"Sunucu STARTTLS sunmadı. Port 25'te TLS zorunlu değildir (fırsatçı); bağlantı düz metin olarak devam ediyor.")
	}

	// --- Kimlik doğrulama yok: sunucudan sunucuya (MTA-to-MTA) teslimatta AUTH
	// kavramı yoktur; gönderenin kimliği karşı sunucu tarafından SPF/DKIM/rDNS
	// kontrolleriyle doğrulanır, burada bizim yapacağımız bir şey yoktur. ---
	emit(model.MailStageAuth, model.MailLayerInfo, model.MailDirectionInfo, "",
		"Doğrudan teslimatta kimlik doğrulama adımı yoktur (relay'e değil, alıcının kendi sunucusuna bağlandık); bu adım atlanıyor.")

	// --- Zarf: MAIL FROM / RCPT TO ---
	fromLine := fmt.Sprintf("MAIL FROM:<%s>", s.fromAddress)
	if err := sc.writeLine(fromLine); err != nil {
		return result, err
	}
	emit(model.MailStageEnvelope, model.MailLayerSMTP, model.MailDirectionClient, fromLine,
		"Zarf açılıyor: gönderen adresini bildiriyoruz. Sunucu içeride bu gönderim için bir kayıt açar.")
	if _, err := s.expect(sc, model.MailStageEnvelope, model.MailLayerSMTP, 250, emit); err != nil {
		return result, err
	}

	rcptLine := fmt.Sprintf("RCPT TO:<%s>", input.To)
	if err := sc.writeLine(rcptLine); err != nil {
		return result, err
	}
	emit(model.MailStageEnvelope, model.MailLayerSMTP, model.MailDirectionClient, rcptLine,
		"Alıcıyı zarfa ekliyoruz. Sunucu burada kota/karaliste/alıcı var mı kontrollerini yapar.")
	if _, err := s.expect(sc, model.MailStageEnvelope, model.MailLayerSMTP, 250, emit); err != nil {
		return result, err
	}

	// --- DATA + mesaj gövdesi ---
	if err := sc.writeLine("DATA"); err != nil {
		return result, err
	}
	emit(model.MailStageContent, model.MailLayerSMTP, model.MailDirectionClient, "DATA",
		"İçerik göndermek istiyoruz. Sunucu 354 ile 'gönder, tek nokta ile bitir' diyecek.")
	if _, err := s.expect(sc, model.MailStageContent, model.MailLayerSMTP, 354, emit); err != nil {
		return result, err
	}

	messageID := generateMessageID(s.fromAddress)
	result.MessageID = messageID
	message := buildRFC5322Message(s.fromAddress, input.To, input.Subject, input.Body, messageID)
	emit(model.MailStageContent, model.MailLayerInfo, model.MailDirectionInfo, "",
		"RFC 5322 mesajı kuruluyor: From/To/Subject/Date/Message-ID başlıkları, boş satır, ardından UTF-8 gövde. Gövdedeki satır başı '.' karakterleri dot-stuffing ile '..' yapılır.")

	// Mesajı ham olarak (başlıklar dahil) log'a ver, sonra tek seferde yaz.
	for _, line := range strings.Split(message, "\r\n") {
		emit(model.MailStageContent, model.MailLayerSMTP, model.MailDirectionClient, line, "")
	}
	if err := sc.writeRaw(message + "\r\n"); err != nil {
		return result, err
	}

	if err := sc.writeLine("."); err != nil {
		return result, err
	}
	emit(model.MailStageContent, model.MailLayerSMTP, model.MailDirectionClient, ".",
		"Tek nokta satırı: mektup bitti. Sunucu şimdi maili kendi disk kuyruğuna yazacak.")
	_, lines, _, err := s.readAndLog(sc, model.MailStageContent, model.MailLayerSMTP, emit)
	if err != nil {
		return result, err
	}
	result.QueueLine = strings.Join(lines, " ")
	emit(model.MailStageContent, model.MailLayerInfo, model.MailDirectionInfo, "",
		"★ Sorumluluk devri ★ Alıcının kendi sunucusu maili kuyruğa aldı ve kuyruk numarası verdi. Bizim işimiz bitti; mailbox'a yazılması artık tamamen onun sözleşmesi.")

	// --- Kapanış ---
	if err := sc.writeLine("QUIT"); err != nil {
		return result, err
	}
	emit(model.MailStageClose, model.MailLayerSMTP, model.MailDirectionClient, "QUIT", "Oturumu kapatıyoruz.")
	if _, err := s.expect(sc, model.MailStageClose, model.MailLayerSMTP, 221, emit); err != nil {
		// QUIT sonrası hatayı yutuyoruz; mail zaten kuyruğa alındı.
		emit(model.MailStageClose, model.MailLayerInfo, model.MailDirectionInfo, "", "Kapanış cevabı okunamadı ama mail kuyruğa alınmıştı.")
	}
	emit(model.MailStageClose, model.MailLayerTCP, model.MailDirectionInfo, "",
		"Kernel'lar FIN/ACK vedalaşmasını yapacak; aktif kapatan taraf kısa süre TIME_WAIT'te bekler, sonra iki taraf da bağlantı kaydını siler.")

	result.Duration = time.Since(start)
	result.SentAt = time.Now()
	return result, nil
}

// resolveMX, alıcının alan adı için MX kaydını ve MX host'unun A kaydını sorar;
// tüm ham paketleri ve çözümü log'a düşer. Dönen host, gerçek teslimat
// bağlantısının kurulacağı adrestir; bulunamazsa çağıran taraf gönderimi durdurur.
func (s MailSenderService) resolveMX(ctx context.Context, domain string, emit func(stage, layer, direction, line, description string)) string {
	request, rawResponse, response, err := s.resolver.query(ctx, domain, dnsTypeMX)
	if len(request) > 0 {
		emit(model.MailStageDNS, model.MailLayerDNS, model.MailDirectionClient, hexPreview(request),
			fmt.Sprintf("Elle kurduğumuz %d byte'lık MX sorgu paketi (rastgele ID + RD=1 + QNAME label'ları) UDP 53'e gönderildi.", len(request)))
	}
	if err != nil {
		emit(model.MailStageDNS, model.MailLayerDNS, model.MailDirectionError, "", fmt.Sprintf("MX sorgusu tamamlanamadı: %v", err))
		return ""
	}
	emit(model.MailStageDNS, model.MailLayerDNS, model.MailDirectionServer, hexPreview(rawResponse),
		fmt.Sprintf("%d byte'lık cevap geldi (cevap kodu %d, %d kayıt). İsim sıkıştırma pointer'ları (0xC0) çözülüyor.",
			len(rawResponse), response.ResponseCode, len(response.Answers)))

	bestHost := ""
	var bestPref uint16
	for _, answer := range response.Answers {
		if answer.Type == dnsTypeMX {
			emit(model.MailStageDNS, model.MailLayerDNS, model.MailDirectionInfo, "",
				fmt.Sprintf("MX kaydı: öncelik %d → %s", answer.MXPreference, answer.MXHost))
			if bestHost == "" || answer.MXPreference < bestPref {
				bestHost = answer.MXHost
				bestPref = answer.MXPreference
			}
		}
	}

	if bestHost == "" {
		emit(model.MailStageDNS, model.MailLayerDNS, model.MailDirectionInfo, "", "MX kaydı bulunamadı.")
		return ""
	}

	emit(model.MailStageDNS, model.MailLayerInfo, model.MailDirectionInfo, "",
		fmt.Sprintf("Nihai teslimat sunucusu: %s. Şimdi bu host'un IP'sini (A kaydı) soruyoruz.", bestHost))

	aReq, aRaw, aResp, aErr := s.resolver.query(ctx, bestHost, dnsTypeA)
	if aErr == nil {
		emit(model.MailStageDNS, model.MailLayerDNS, model.MailDirectionClient, hexPreview(aReq),
			fmt.Sprintf("%s için A kaydı sorgusu gönderildi.", bestHost))
		for _, answer := range aResp.Answers {
			if answer.Type == dnsTypeA {
				emit(model.MailStageDNS, model.MailLayerDNS, model.MailDirectionServer, hexPreview(aRaw),
					fmt.Sprintf("%s → %s", bestHost, answer.IP))
			}
		}
	}

	return bestHost
}

// hasCapability, EHLO cevabındaki yetenek satırları arasında verilen ismin
// (örn. "STARTTLS") geçip geçmediğine bakar.
func hasCapability(lines []string, name string) bool {
	for _, line := range lines {
		if strings.EqualFold(strings.TrimSpace(line), name) {
			return true
		}
	}
	return false
}

// expect, cevabı okur, log'lar ve beklenen kodla eşleşmezse hata döner.
func (s MailSenderService) expect(sc *smtpConn, stage, layer string, wantCode int, emit func(stage, layer, direction, line, description string)) ([]string, error) {
	code, lines, _, err := s.readAndLog(sc, stage, layer, emit)
	if err != nil {
		return nil, err
	}
	if code != wantCode {
		emit(stage, layer, model.MailDirectionError, "", fmt.Sprintf("Beklenen %d, gelen %d — akış durduruluyor.", wantCode, code))
		return lines, fmt.Errorf("smtp sunucusu %d yerine %d döndü: %s", wantCode, code, strings.Join(lines, " "))
	}
	return lines, nil
}

// readAndLog, sunucudan gelen (çok satırlı olabilen) cevabı okur ve her satırı
// S→C yönünde log'lar.
func (s MailSenderService) readAndLog(sc *smtpConn, stage, layer string, emit func(stage, layer, direction, line, description string)) (int, []string, string, error) {
	code, lines, raw, err := sc.readReply()
	if err != nil {
		emit(stage, layer, model.MailDirectionError, "", fmt.Sprintf("Cevap okunamadı: %v", err))
		return 0, nil, raw, err
	}
	for _, rawLine := range strings.Split(raw, "\n") {
		emit(stage, layer, model.MailDirectionServer, rawLine, "")
	}
	return code, lines, raw, nil
}

// --- Yardımcılar ---

func buildRFC5322Message(from, to, subject, body, messageID string) string {
	headers := []string{
		"From: <" + from + ">",
		"To: <" + to + ">",
		"Subject: " + encodeHeaderValue(subject),
		"Date: " + time.Now().Format(time.RFC1123Z),
		"Message-ID: <" + messageID + ">",
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=utf-8",
		"Content-Transfer-Encoding: 8bit",
	}
	return strings.Join(headers, "\r\n") + "\r\n\r\n" + dotStuff(body)
}

// encodeHeaderValue, başlıkta ASCII dışı karakter varsa RFC 2047 "encoded-word"
// (=?UTF-8?B?...?=) biçimine çevirir; aksi halde olduğu gibi bırakır.
func encodeHeaderValue(value string) string {
	ascii := true
	for i := 0; i < len(value); i++ {
		if value[i] > 127 {
			ascii = false
			break
		}
	}
	if ascii {
		return value
	}
	return "=?UTF-8?B?" + encodeBase64([]byte(value)) + "?="
}

func generateMessageID(username string) string {
	buffer := make([]byte, 8)
	_, _ = rand.Read(buffer)
	domain := domainOf(username)
	if domain == "" {
		domain = "localhost"
	}
	return fmt.Sprintf("%d.%x@%s", time.Now().UnixNano(), buffer, domain)
}

func domainOf(address string) string {
	at := strings.LastIndex(address, "@")
	if at < 0 || at == len(address)-1 {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(address[at+1:]))
}

func localHostname() string {
	name, err := os.Hostname()
	if err != nil || strings.TrimSpace(name) == "" {
		return "netscope.local"
	}
	return name
}

func tlsVersionName(version uint16) string {
	switch version {
	case tls.VersionTLS13:
		return "TLS 1.3"
	case tls.VersionTLS12:
		return "TLS 1.2"
	case tls.VersionTLS11:
		return "TLS 1.1"
	case tls.VersionTLS10:
		return "TLS 1.0"
	default:
		return fmt.Sprintf("0x%04X", version)
	}
}

// hexPreview, bir paketin ilk byte'larını "3a 1f 00 ..." biçiminde okunur bir
// önizlemeye çevirir (tamamı çok uzun olabileceği için kısaltılır).
func hexPreview(data []byte) string {
	const maxBytes = 48
	limit := len(data)
	truncated := false
	if limit > maxBytes {
		limit = maxBytes
		truncated = true
	}

	parts := make([]string, 0, limit)
	for i := 0; i < limit; i++ {
		parts = append(parts, fmt.Sprintf("%02x", data[i]))
	}
	preview := strings.Join(parts, " ")
	if truncated {
		preview += fmt.Sprintf(" … (+%d byte)", len(data)-maxBytes)
	}
	return preview
}
