package service

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/mirza-simsek/net-scope/backend/common/model"
)

const (
	defaultWakeOnLANBroadcastIP = "255.255.255.255"
	defaultWakeOnLANPort        = 9
)

type IWakeOnLANService interface {
	Wake(ctx context.Context, input model.WakeOnLANInput) (model.WakeOnLANResult, error)
}

type WakeOnLANService struct{}

func NewWakeOnLANService() WakeOnLANService {
	return WakeOnLANService{}
}

func (WakeOnLANService) Wake(ctx context.Context, input model.WakeOnLANInput) (model.WakeOnLANResult, error) {
	mac, err := parseMACAddress(input.MACAddress)
	if err != nil {
		return model.WakeOnLANResult{}, err
	}

	broadcastIP := strings.TrimSpace(input.BroadcastIP)
	if broadcastIP == "" {
		broadcastIP = defaultWakeOnLANBroadcastIP
	}
	if net.ParseIP(broadcastIP).To4() == nil {
		return model.WakeOnLANResult{}, errors.New("broadcast IP geçerli bir IPv4 adresi olmalıdır")
	}

	port := input.Port
	if port == 0 {
		port = defaultWakeOnLANPort
	}
	if port < 1 || port > 65535 {
		return model.WakeOnLANResult{}, errors.New("port 1 ile 65535 arasında olmalıdır")
	}

	packet := buildMagicPacket(mac)
	if err := sendUDPPacket(ctx, broadcastIP, port, packet); err != nil {
		return model.WakeOnLANResult{}, fmt.Errorf("Wake-on-LAN paketi gönderilemedi: %w", err)
	}

	return model.WakeOnLANResult{
		MACAddress:  strings.ToUpper(mac.String()),
		BroadcastIP: broadcastIP,
		Port:        port,
		SentAt:      time.Now(),
	}, nil
}

func parseMACAddress(raw string) (net.HardwareAddr, error) {
	value := strings.TrimSpace(strings.ReplaceAll(raw, "-", ":"))
	if value == "" {
		return nil, errors.New("MAC adresi zorunludur")
	}

	mac, err := net.ParseMAC(value)
	if err != nil || len(mac) != 6 {
		return nil, errors.New("MAC adresi geçerli olmalıdır")
	}

	return mac, nil
}

func buildMagicPacket(mac net.HardwareAddr) []byte {
	packet := make([]byte, 0, 102)
	for index := 0; index < 6; index++ {
		packet = append(packet, 0xFF)
	}

	for index := 0; index < 16; index++ {
		packet = append(packet, mac...)
	}

	return packet
}

func sendUDPPacket(ctx context.Context, broadcastIP string, port int, packet []byte) error {
	conn, err := net.ListenPacket("udp4", "0.0.0.0:0")
	if err != nil {
		return err
	}
	defer conn.Close()

	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(2 * time.Second)
	}
	if err := conn.SetDeadline(deadline); err != nil {
		return err
	}

	_, err = conn.WriteTo(packet, &net.UDPAddr{
		IP:   net.ParseIP(broadcastIP),
		Port: port,
	})
	return err
}
