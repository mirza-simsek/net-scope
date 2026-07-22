package viewmodel

import (
	"errors"
	"strings"
	"time"

	"github.com/mirza-simsek/net-scope/backend/common/model"
)

type PortCheckRequest struct {
	Target    string `json:"target"`
	Port      int    `json:"port"`
	TimeoutMs int    `json:"timeoutMs"`
}

func (r PortCheckRequest) Validate() error {
	if strings.TrimSpace(r.Target) == "" {
		return errors.New("hedef zorunludur")
	}
	if r.Port < 1 || r.Port > 65535 {
		return errors.New("port 1 ile 65535 arasında olmalıdır")
	}
	return nil
}

func (r PortCheckRequest) ToServiceInput() model.PortCheckInput {
	return model.PortCheckInput{
		Target:    r.Target,
		Port:      r.Port,
		TimeoutMs: r.TimeoutMs,
	}
}

type PortCheckResponse struct {
	Success    bool   `json:"success"`
	Target     string `json:"target"`
	Port       int    `json:"port"`
	Status     string `json:"status"`
	Message    string `json:"message"`
	DurationMs int64  `json:"durationMs"`
	CheckedAt  string `json:"checkedAt"`
}

func NewPortCheckResponse(result model.PortCheckResult) PortCheckResponse {
	return PortCheckResponse{
		Success:    true,
		Target:     result.Target,
		Port:       result.Port,
		Status:     result.Status,
		Message:    result.Message,
		DurationMs: result.Duration.Milliseconds(),
		CheckedAt:  result.CheckedAt.UTC().Format(time.RFC3339),
	}
}
