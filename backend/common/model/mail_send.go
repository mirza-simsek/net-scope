package model

import "time"

// Gönderim akışının aşamaları; frontend'deki stepper bu anahtarlarla eşleşir.
const (
	MailStageDNS      = "dns"
	MailStageCapture  = "capture"
	MailStageTCP      = "tcp"
	MailStageGreeting = "greeting"
	MailStageTLS      = "tls"
	MailStageAuth     = "auth"
	MailStageEnvelope = "envelope"
	MailStageContent  = "content"
	MailStageClose    = "close"
)

// Log satırının hangi protokol katmanına ait olduğu.
const (
	MailLayerDNS  = "DNS"
	MailLayerTCP  = "TCP"
	MailLayerTLS  = "TLS"
	MailLayerAuth = "AUTH"
	MailLayerSMTP = "SMTP"
	MailLayerPcap = "PCAP"
	MailLayerInfo = "BİLGİ"
)

// Log satırının yönü: bizden sunucuya, sunucudan bize veya açıklayıcı bilgi.
const (
	MailDirectionClient = "C→S"
	MailDirectionServer = "S→C"
	MailDirectionInfo   = "bilgi"
	MailDirectionError  = "hata"
)

type MailSendInput struct {
	To      string
	Subject string
	Body    string
	// MXHost dolu ise DNS'ten MX çözümlemesi yapılmaz; teslimat doğrudan bu
	// sunucuya kurulur (elle MX override).
	MXHost string
}

type MailSendResult struct {
	To        string
	MessageID string
	QueueLine string
	MXHost    string
	Duration  time.Duration
	SentAt    time.Time
}

// MailLogEvent gönderim sırasında üretilen tek bir canlı log satırıdır.
// Line ham protokol satırını (varsa), Description Türkçe açıklamayı taşır.
type MailLogEvent struct {
	Timestamp   time.Time
	Stage       string
	Layer       string
	Direction   string
	Line        string
	Description string
}
