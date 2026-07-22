package viewmodel

import (
	"errors"
	"strings"
	"time"

	"github.com/mirza-simsek/net-scope/backend/common/model"
)

type DNSCheckRequest struct {
	Domain     string `json:"domain"`
	RecordType string `json:"recordType"`
	TimeoutMs  int    `json:"timeoutMs"`
}

func (r DNSCheckRequest) Validate() error {
	if strings.TrimSpace(r.Domain) == "" {
		return errors.New("domain zorunludur")
	}
	return nil
}

func (r DNSCheckRequest) ToServiceInput() model.DNSCheckInput {
	return model.DNSCheckInput{
		Domain:     r.Domain,
		RecordType: r.RecordType,
		TimeoutMs:  r.TimeoutMs,
	}
}

type DNSServerResultResponse struct {
	Server     string   `json:"server"`
	IP         string   `json:"ip"`
	Location   string   `json:"location"`
	Lat        float64  `json:"lat"`
	Lng        float64  `json:"lng"`
	Status     string   `json:"status"`
	Values     []string `json:"values"`
	Message    string   `json:"message"`
	DurationMs int64    `json:"durationMs"`
}

type DNSCheckResponse struct {
	Success    bool                      `json:"success"`
	Domain     string                    `json:"domain"`
	RecordType string                    `json:"recordType"`
	Servers    []DNSServerResultResponse `json:"servers"`
	DurationMs int64                     `json:"durationMs"`
	CheckedAt  string                    `json:"checkedAt"`
}

func NewDNSCheckResponse(result model.DNSCheckResult) DNSCheckResponse {
	servers := make([]DNSServerResultResponse, len(result.Servers))
	for i, server := range result.Servers {
		values := server.Values
		if values == nil {
			values = []string{}
		}

		servers[i] = DNSServerResultResponse{
			Server:     server.Server.Name,
			IP:         server.Server.IP,
			Location:   server.Server.Location,
			Lat:        server.Server.Lat,
			Lng:        server.Server.Lng,
			Status:     server.Status,
			Values:     values,
			Message:    server.Message,
			DurationMs: server.Duration.Milliseconds(),
		}
	}

	return DNSCheckResponse{
		Success:    true,
		Domain:     result.Domain,
		RecordType: result.RecordType,
		Servers:    servers,
		DurationMs: result.Duration.Milliseconds(),
		CheckedAt:  result.CheckedAt.UTC().Format(time.RFC3339),
	}
}
