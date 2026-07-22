package viewmodel

import (
	"errors"
	"strings"

	"github.com/mirza-simsek/net-scope/backend/common/model"
)

type MailSendRequest struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
	MXHost  string `json:"mxHost"`
}

func (r MailSendRequest) Validate() error {
	to := strings.TrimSpace(r.To)
	if to == "" {
		return errors.New("alıcı adresi zorunludur")
	}
	at := strings.LastIndex(to, "@")
	if at <= 0 || at == len(to)-1 || strings.Contains(to, " ") {
		return errors.New("geçerli bir e-posta adresi giriniz")
	}
	if strings.TrimSpace(r.Subject) == "" {
		return errors.New("konu zorunludur")
	}
	if strings.TrimSpace(r.Body) == "" {
		return errors.New("mesaj gövdesi zorunludur")
	}
	if mx := strings.TrimSpace(r.MXHost); mx != "" && strings.Contains(mx, " ") {
		return errors.New("geçerli bir MX sunucu adresi giriniz")
	}
	return nil
}

func (r MailSendRequest) ToServiceInput() model.MailSendInput {
	return model.MailSendInput{
		To:      strings.TrimSpace(r.To),
		Subject: strings.TrimSpace(r.Subject),
		Body:    r.Body,
		MXHost:  strings.TrimSpace(r.MXHost),
	}
}

// MailLogEventMessage, SSE üzerinden gönderilen tek bir log satırıdır.
type MailLogEventMessage struct {
	Type        string `json:"type"`
	Timestamp   string `json:"timestamp"`
	Stage       string `json:"stage"`
	Layer       string `json:"layer"`
	Direction   string `json:"direction"`
	Line        string `json:"line"`
	Description string `json:"description"`
}

func NewMailLogEventMessage(event model.MailLogEvent) MailLogEventMessage {
	timestamp := ""
	if !event.Timestamp.IsZero() {
		timestamp = event.Timestamp.Format("15:04:05.000")
	}
	return MailLogEventMessage{
		Type:        "log",
		Timestamp:   timestamp,
		Stage:       event.Stage,
		Layer:       event.Layer,
		Direction:   event.Direction,
		Line:        event.Line,
		Description: event.Description,
	}
}

// MailSendDoneMessage, gönderim başarıyla tamamlandığında gönderilen özet.
type MailSendDoneMessage struct {
	Type       string `json:"type"`
	To         string `json:"to"`
	MessageID  string `json:"messageId"`
	QueueLine  string `json:"queueLine"`
	MXHost     string `json:"mxHost"`
	DurationMs int64  `json:"durationMs"`
	SentAt     string `json:"sentAt"`
}

func NewMailSendDoneMessage(result model.MailSendResult) MailSendDoneMessage {
	sentAt := ""
	if !result.SentAt.IsZero() {
		sentAt = result.SentAt.Format("2006-01-02 15:04:05")
	}
	return MailSendDoneMessage{
		Type:       "done",
		To:         result.To,
		MessageID:  result.MessageID,
		QueueLine:  result.QueueLine,
		MXHost:     result.MXHost,
		DurationMs: result.Duration.Milliseconds(),
		SentAt:     sentAt,
	}
}

// MailSendErrorMessage, akış sırasında oluşan hatayı bildirir.
type MailSendErrorMessage struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

func NewMailSendErrorMessage(message string) MailSendErrorMessage {
	return MailSendErrorMessage{Type: "error", Message: message}
}
