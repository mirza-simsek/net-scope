package viewmodel

import (
	"errors"
	"strings"
	"time"

	"github.com/mirza-simsek/net-scope/backend/common/model"
)

const (
	PacketCaptureMessageTypePacket = "packet"
	PacketCaptureMessageTypeError  = "error"
	PacketCaptureMessageTypeDone   = "done"
)

type PacketCaptureRequest struct {
	Interface  string
	Filter     string
	MaxPackets int
}

func (r PacketCaptureRequest) Validate() error {
	if strings.TrimSpace(r.Interface) == "" {
		return errors.New("ağ arayüzü zorunludur")
	}
	if r.MaxPackets < 0 {
		return errors.New("maksimum paket sayısı negatif olamaz")
	}
	if r.MaxPackets > 5000 {
		return errors.New("en fazla 5000 paket yakalanabilir")
	}
	return nil
}

func (r PacketCaptureRequest) ToServiceInput() model.PacketCaptureInput {
	return model.PacketCaptureInput{
		Interface:  r.Interface,
		Filter:     r.Filter,
		MaxPackets: r.MaxPackets,
	}
}

type PacketCaptureInterfaceResponse struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Addresses   []string `json:"addresses"`
}

type PacketCaptureInterfacesResponse struct {
	Success    bool                             `json:"success"`
	Interfaces []PacketCaptureInterfaceResponse `json:"interfaces"`
}

func NewPacketCaptureInterfacesResponse(interfaces []model.PacketCaptureInterface) PacketCaptureInterfacesResponse {
	items := make([]PacketCaptureInterfaceResponse, 0, len(interfaces))
	for _, item := range interfaces {
		items = append(items, PacketCaptureInterfaceResponse{
			Name:        item.Name,
			Description: item.Description,
			Addresses:   item.Addresses,
		})
	}

	return PacketCaptureInterfacesResponse{
		Success:    true,
		Interfaces: items,
	}
}

type PacketLayerResponse struct {
	Name    string            `json:"name"`
	Details map[string]string `json:"details"`
}

type CapturedPacketResponse struct {
	Number          int                   `json:"number"`
	Timestamp       string                `json:"timestamp"`
	SourceIP        string                `json:"sourceIp"`
	DestinationIP   string                `json:"destinationIp"`
	SourcePort      int                   `json:"sourcePort"`
	DestinationPort int                   `json:"destinationPort"`
	Protocol        string                `json:"protocol"`
	Length          int                   `json:"length"`
	Info            string                `json:"info"`
	Layers          []PacketLayerResponse `json:"layers"`
}

func NewCapturedPacketResponse(packet model.CapturedPacket) CapturedPacketResponse {
	layerResponses := make([]PacketLayerResponse, 0, len(packet.Layers))
	for _, layer := range packet.Layers {
		layerResponses = append(layerResponses, PacketLayerResponse{
			Name:    layer.Name,
			Details: layer.Details,
		})
	}

	return CapturedPacketResponse{
		Number:          packet.Number,
		Timestamp:       packet.Timestamp.UTC().Format(time.RFC3339Nano),
		SourceIP:        packet.SourceIP,
		DestinationIP:   packet.DestinationIP,
		SourcePort:      packet.SourcePort,
		DestinationPort: packet.DestinationPort,
		Protocol:        packet.Protocol,
		Length:          packet.Length,
		Info:            packet.Info,
		Layers:          layerResponses,
	}
}

// PacketCaptureMessage, canlı yakalama sırasında WebSocket üzerinden
// gönderilen tüm mesaj türlerini (paket/hata/bitiş) tek tipte taşır.
type PacketCaptureMessage struct {
	Type    string                  `json:"type"`
	Packet  *CapturedPacketResponse `json:"packet,omitempty"`
	Message string                  `json:"message,omitempty"`
	Total   int                     `json:"total,omitempty"`
}

func NewPacketMessage(packet model.CapturedPacket) PacketCaptureMessage {
	response := NewCapturedPacketResponse(packet)
	return PacketCaptureMessage{
		Type:   PacketCaptureMessageTypePacket,
		Packet: &response,
	}
}

func NewPacketCaptureErrorMessage(message string) PacketCaptureMessage {
	return PacketCaptureMessage{
		Type:    PacketCaptureMessageTypeError,
		Message: message,
	}
}

func NewPacketCaptureDoneMessage(total int) PacketCaptureMessage {
	return PacketCaptureMessage{
		Type:  PacketCaptureMessageTypeDone,
		Total: total,
	}
}
