package service

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/mirza-simsek/net-scope/backend/common/model"
)

const mailCaptureMaxPackets = 300

// MailPacketCapturer, gönderim sırasında gerçek ağ trafiğini (SYN/SYN-ACK,
// TLS kayıtları, DNS) mevcut pcap altyapısıyla eşzamanlı yakalayıp log akışına
// düşürür. BPF erişimi yoksa yakalama sessizce atlanır, gönderim etkilenmez.
type MailPacketCapturer struct {
	capture IPacketCaptureService
}

func NewMailPacketCapturer(capture IPacketCaptureService) MailPacketCapturer {
	return MailPacketCapturer{capture: capture}
}

// CaptureDuring, verilen ctx iptal edilene (gönderim bitene) kadar arka planda
// yakalama yapar. Bloklamaz; hemen döner.
func (c MailPacketCapturer) CaptureDuring(ctx context.Context, host string, port int, onEvent func(model.MailLogEvent)) {
	iface, err := defaultCaptureInterface()
	if err != nil {
		onEvent(mailInfoEvent(model.MailLayerPcap,
			fmt.Sprintf("Yakalanacak ağ arayüzü bulunamadı (%v); yakalama atlandı.", err)))
		return
	}

	filter := fmt.Sprintf("tcp port %d or tcp port 25 or udp port 53", port)
	onEvent(mailInfoEvent(model.MailLayerPcap,
		fmt.Sprintf("Gerçek trafik '%s' arayüzünde, '%s' filtresiyle eşzamanlı yakalanıyor. SYN/SYN-ACK, TLS kayıtları ve DNS aşağıda gerçek değerleriyle görünecek.", iface, filter)))

	input := model.PacketCaptureInput{
		Interface:  iface,
		Filter:     filter,
		MaxPackets: mailCaptureMaxPackets,
	}

	go func() {
		err := c.capture.Capture(ctx, input, func(packet model.CapturedPacket) {
			onEvent(capturedPacketToEvent(packet))
		})
		if err != nil && ctx.Err() == nil {
			onEvent(mailInfoEvent(model.MailLayerPcap,
				fmt.Sprintf("Paket yakalama başlatılamadı (macOS'ta BPF erişimi/yönetici yetkisi gerekir): %v — gönderim akışı etkilenmedi.", err)))
		}
	}()
}

func capturedPacketToEvent(packet model.CapturedPacket) model.MailLogEvent {
	line := fmt.Sprintf("#%d %s %s → %s | %s",
		packet.Number, packet.Protocol, endpoint(packet.SourceIP, packet.SourcePort), endpoint(packet.DestinationIP, packet.DestinationPort), packet.Info)

	return model.MailLogEvent{
		Timestamp:   packet.Timestamp,
		Stage:       model.MailStageCapture,
		Layer:       model.MailLayerPcap,
		Direction:   model.MailDirectionInfo,
		Line:        line,
		Description: describeCapturedLayers(packet),
	}
}

func endpoint(ip string, port int) string {
	if ip == "" {
		return "?"
	}
	if port == 0 {
		return ip
	}
	return ip + ":" + strconv.Itoa(port)
}

func describeCapturedLayers(packet model.CapturedPacket) string {
	names := make([]string, 0, len(packet.Layers))
	for _, layer := range packet.Layers {
		names = append(names, layer.Name)
	}
	if len(names) == 0 {
		return ""
	}
	return "Katmanlar: " + strings.Join(names, " › ")
}

func mailInfoEvent(layer, description string) model.MailLogEvent {
	return model.MailLogEvent{
		Stage:       model.MailStageCapture,
		Layer:       layer,
		Direction:   model.MailDirectionInfo,
		Description: description,
	}
}

// defaultCaptureInterface, yukarı durumda, loopback olmayan ve global bir IPv4
// adresi taşıyan ilk ağ arayüzünün adını döner.
func defaultCaptureInterface() (string, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return "", err
	}

	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addresses, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, address := range addresses {
			ipNet, ok := address.(*net.IPNet)
			if ok && ipNet.IP.To4() != nil && ipNet.IP.IsGlobalUnicast() {
				return iface.Name, nil
			}
		}
	}

	return "", fmt.Errorf("uygun arayüz yok")
}
