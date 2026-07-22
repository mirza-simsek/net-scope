package handlers

import (
	"bufio"
	"context"
	"encoding/json"

	"github.com/gofiber/fiber/v2"
	"github.com/mirza-simsek/net-scope/backend/api/viewmodel"
	"github.com/mirza-simsek/net-scope/backend/common/model"
	"github.com/mirza-simsek/net-scope/backend/common/service"
	"github.com/valyala/fasthttp"
)

type MailSendHandler struct {
	mailSenderService service.IMailSenderService
}

func NewMailSendHandler(mailSenderService service.IMailSenderService) MailSendHandler {
	return MailSendHandler{mailSenderService: mailSenderService}
}

// Send, mail gönderimini Server-Sent Events (SSE) olarak akıtır: DNS'ten
// kapanışa kadar üretilen her log satırı `data: {json}\n\n` biçiminde anında
// tarayıcıya gönderilir. Son olarak "done" veya "error" olayı yollanır.
func (h MailSendHandler) Send(c *fiber.Ctx) error {
	var request viewmodel.MailSendRequest
	if err := c.BodyParser(&request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "geçersiz istek gövdesi")
	}
	if err := request.Validate(); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("X-Accel-Buffering", "no")

	input := request.ToServiceInput()

	// Gönderim (ana akış) ve eşzamanlı paket yakalama farklı goroutine'lerden
	// olay üretir; hepsini tek kanala toplayıp stream writer'da sırayla yazarız.
	events := make(chan model.MailLogEvent, 256)
	type sendOutcome struct {
		result model.MailSendResult
		err    error
	}
	finished := make(chan sendOutcome, 1)

	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		result, err := h.mailSenderService.Send(ctx, input, func(event model.MailLogEvent) {
			select {
			case events <- event:
			case <-ctx.Done():
			}
		})
		finished <- sendOutcome{result: result, err: err}
	}()

	c.Context().SetBodyStreamWriter(fasthttp.StreamWriter(func(w *bufio.Writer) {
		defer cancel()

		writeEvent := func(payload any) bool {
			data, err := json.Marshal(payload)
			if err != nil {
				return false
			}
			if _, err := w.WriteString("data: " + string(data) + "\n\n"); err != nil {
				return false
			}
			return w.Flush() == nil
		}

		for {
			select {
			case event := <-events:
				if !writeEvent(viewmodel.NewMailLogEventMessage(event)) {
					return
				}

			case outcome := <-finished:
				// Gönderim bitti; kanaldaki kalan olayları boşalt, sonra özeti yaz.
				drained := true
				for drained {
					select {
					case event := <-events:
						if !writeEvent(viewmodel.NewMailLogEventMessage(event)) {
							return
						}
					default:
						drained = false
					}
				}

				if outcome.err != nil {
					writeEvent(viewmodel.NewMailSendErrorMessage(outcome.err.Error()))
				} else {
					writeEvent(viewmodel.NewMailSendDoneMessage(outcome.result))
				}
				return
			}
		}
	}))

	return nil
}
