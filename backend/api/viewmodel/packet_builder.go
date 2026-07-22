package viewmodel

import (
	"errors"
	"strings"
	"time"

	"github.com/mirza-simsek/net-scope/backend/common/model"
)

const packetBuilderMaxPayloadBytes = 1400

type PacketBuilderInterfaceResponse struct {
	Name string `json:"name"`
	IP   string `json:"ip"`
	MAC  string `json:"mac"`
}

type PacketBuilderInterfacesResponse struct {
	Success    bool                             `json:"success"`
	Interfaces []PacketBuilderInterfaceResponse `json:"interfaces"`
}

func NewPacketBuilderInterfacesResponse(interfaces []model.PacketBuilderInterface) PacketBuilderInterfacesResponse {
	items := make([]PacketBuilderInterfaceResponse, 0, len(interfaces))
	for _, item := range interfaces {
		items = append(items, PacketBuilderInterfaceResponse{
			Name: item.Name,
			IP:   item.IP,
			MAC:  item.MAC,
		})
	}

	return PacketBuilderInterfacesResponse{
		Success:    true,
		Interfaces: items,
	}
}

type ResolveMacRequest struct {
	Interface     string `json:"interface"`
	DestinationIP string `json:"destinationIp"`
}

func (r ResolveMacRequest) Validate() error {
	if strings.TrimSpace(r.Interface) == "" {
		return errors.New("ağ arayüzü zorunludur")
	}
	if strings.TrimSpace(r.DestinationIP) == "" {
		return errors.New("hedef IP zorunludur")
	}
	return nil
}

func (r ResolveMacRequest) ToServiceInput() model.ResolveMacInput {
	return model.ResolveMacInput{
		Interface:     r.Interface,
		DestinationIP: r.DestinationIP,
	}
}

type ResolveMacResponse struct {
	Success    bool   `json:"success"`
	MACAddress string `json:"macAddress"`
	ViaGateway bool   `json:"viaGateway"`
}

func NewResolveMacResponse(result model.ResolveMacResult) ResolveMacResponse {
	return ResolveMacResponse{
		Success:    true,
		MACAddress: result.MACAddress,
		ViaGateway: result.ViaGateway,
	}
}

type TCPFlagsRequest struct {
	SYN bool `json:"syn"`
	ACK bool `json:"ack"`
	FIN bool `json:"fin"`
	RST bool `json:"rst"`
	PSH bool `json:"psh"`
}

type BuildPacketRequest struct {
	Interface       string           `json:"interface"`
	Protocol        string           `json:"protocol"`
	DestinationIP   string           `json:"destinationIp"`
	DestinationPort int              `json:"destinationPort"`
	Payload         string           `json:"payload"`
	Flags           *TCPFlagsRequest `json:"flags,omitempty"`
	SourcePort      int              `json:"sourcePort,omitempty"`
	DestinationMAC  string           `json:"destinationMac,omitempty"`
	Sequence        uint32           `json:"sequence,omitempty"`
	Acknowledgment  uint32           `json:"acknowledgment,omitempty"`
}

func (r BuildPacketRequest) Validate() error {
	if strings.TrimSpace(r.Interface) == "" {
		return errors.New("ağ arayüzü zorunludur")
	}
	if r.Protocol != model.PacketBuilderProtocolTCP && r.Protocol != model.PacketBuilderProtocolUDP {
		return errors.New("protokol 'tcp' ya da 'udp' olmalıdır")
	}
	if strings.TrimSpace(r.DestinationIP) == "" {
		return errors.New("hedef IP zorunludur")
	}
	if r.DestinationPort < 1 || r.DestinationPort > 65535 {
		return errors.New("hedef port 1 ile 65535 arasında olmalıdır")
	}
	if len(r.Payload) > packetBuilderMaxPayloadBytes {
		return errors.New("payload en fazla 1400 bayt olabilir")
	}
	if r.SourcePort != 0 && (r.SourcePort < 1 || r.SourcePort > 65535) {
		return errors.New("kaynak port 1 ile 65535 arasında olmalıdır")
	}
	return nil
}

func (r BuildPacketRequest) ToServiceInput() model.BuildPacketInput {
	var flags model.TCPFlags
	if r.Flags != nil {
		flags = model.TCPFlags{
			SYN: r.Flags.SYN,
			ACK: r.Flags.ACK,
			FIN: r.Flags.FIN,
			RST: r.Flags.RST,
			PSH: r.Flags.PSH,
		}
	}

	return model.BuildPacketInput{
		Interface:       r.Interface,
		Protocol:        r.Protocol,
		DestinationIP:   r.DestinationIP,
		DestinationPort: r.DestinationPort,
		Payload:         r.Payload,
		Flags:           flags,
		SourcePort:      r.SourcePort,
		DestinationMAC:  r.DestinationMAC,
		Sequence:        r.Sequence,
		Acknowledgment:  r.Acknowledgment,
	}
}

type BuildPacketResponse struct {
	Success        bool   `json:"success"`
	SourceIP       string `json:"sourceIp"`
	SourcePort     int    `json:"sourcePort"`
	DestinationMAC string `json:"destinationMac"`
	ViaGateway     bool   `json:"viaGateway"`
	Length         int    `json:"length"`
	HexDump        string `json:"hexDump"`
	Summary        string `json:"summary"`
	SentAt         string `json:"sentAt"`
}

func NewBuildPacketResponse(result model.BuildPacketResult) BuildPacketResponse {
	return BuildPacketResponse{
		Success:        true,
		SourceIP:       result.SourceIP,
		SourcePort:     result.SourcePort,
		DestinationMAC: result.DestinationMAC,
		ViaGateway:     result.ViaGateway,
		Length:         result.Length,
		HexDump:        result.HexDump,
		Summary:        result.Summary,
		SentAt:         result.SentAt.UTC().Format(time.RFC3339),
	}
}
