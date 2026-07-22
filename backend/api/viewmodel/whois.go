package viewmodel

import (
	"errors"
	"strings"
	"time"

	"github.com/mirza-simsek/net-scope/backend/common/model"
)

type WhoisRequest struct {
	Domain string `json:"domain"`
}

func (r WhoisRequest) Validate() error {
	if strings.TrimSpace(r.Domain) == "" {
		return errors.New("domain zorunludur")
	}
	return nil
}

func (r WhoisRequest) ToServiceInput() model.WhoisInput {
	return model.WhoisInput{Domain: r.Domain}
}

type WhoisResponse struct {
	Success     bool     `json:"success"`
	Domain      string   `json:"domain"`
	WhoisServer string   `json:"whoisServer"`
	Registrar   string   `json:"registrar"`
	CreatedAt   string   `json:"createdAt"`
	UpdatedAt   string   `json:"updatedAt"`
	ExpiresAt   string   `json:"expiresAt"`
	NameServers []string `json:"nameServers"`
	Status      []string `json:"status"`
	Raw         string   `json:"raw"`
	DurationMs  int64    `json:"durationMs"`
	CheckedAt   string   `json:"checkedAt"`
}

func NewWhoisResponse(result model.WhoisResult) WhoisResponse {
	nameServers := result.NameServers
	if nameServers == nil {
		nameServers = []string{}
	}

	status := result.Status
	if status == nil {
		status = []string{}
	}

	return WhoisResponse{
		Success:     true,
		Domain:      result.Domain,
		WhoisServer: result.WhoisServer,
		Registrar:   result.Registrar,
		CreatedAt:   result.CreatedAt,
		UpdatedAt:   result.UpdatedAt,
		ExpiresAt:   result.ExpiresAt,
		NameServers: nameServers,
		Status:      status,
		Raw:         result.Raw,
		DurationMs:  result.Duration.Milliseconds(),
		CheckedAt:   result.CheckedAt.UTC().Format(time.RFC3339),
	}
}
