package viewmodel

import (
	"errors"
	"strings"
	"time"

	"github.com/mirza-simsek/net-scope/backend/common/model"
)

type WakeOnLANRequest struct {
	MACAddress  string `json:"macAddress"`
	BroadcastIP string `json:"broadcastIp"`
	Port        int    `json:"port"`
}

func (r WakeOnLANRequest) Validate() error {
	if strings.TrimSpace(r.MACAddress) == "" {
		return errors.New("MAC adresi zorunludur")
	}

	return nil
}

func (r WakeOnLANRequest) ToServiceInput() model.WakeOnLANInput {
	return model.WakeOnLANInput{
		MACAddress:  r.MACAddress,
		BroadcastIP: r.BroadcastIP,
		Port:        r.Port,
	}
}

type WakeOnLANResponse struct {
	Success     bool   `json:"success"`
	MACAddress  string `json:"macAddress"`
	BroadcastIP string `json:"broadcastIp"`
	Port        int    `json:"port"`
	SentAt      string `json:"sentAt"`
}

func NewWakeOnLANResponse(result model.WakeOnLANResult) WakeOnLANResponse {
	return WakeOnLANResponse{
		Success:     true,
		MACAddress:  result.MACAddress,
		BroadcastIP: result.BroadcastIP,
		Port:        result.Port,
		SentAt:      result.SentAt.UTC().Format(time.RFC3339),
	}
}
