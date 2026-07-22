package service

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
	"github.com/google/gopacket/pcap"
	"github.com/mirza-simsek/net-scope/backend/common/model"
)

const (
	defaultPacketCaptureMaxPackets = 500
	packetCaptureSnapLen           = 65536
	packetCaptureReadTimeout       = 500 * time.Millisecond
)

type IPacketCaptureService interface {
	ListInterfaces() ([]model.PacketCaptureInterface, error)
	Capture(ctx context.Context, input model.PacketCaptureInput, onPacket func(model.CapturedPacket)) error
}

type PacketCaptureService struct {
	maxPackets int
}

func NewPacketCaptureService(maxPackets int) PacketCaptureService {
	if maxPackets <= 0 {
		maxPackets = defaultPacketCaptureMaxPackets
	}

	return PacketCaptureService{maxPackets: maxPackets}
}

func (s PacketCaptureService) ListInterfaces() ([]model.PacketCaptureInterface, error) {
	devices, err := pcap.FindAllDevs()
	if err != nil {
		return nil, fmt.Errorf("ağ arayüzleri listelenemedi: %w", err)
	}

	interfaces := make([]model.PacketCaptureInterface, 0, len(devices))
	for _, device := range devices {
		addresses := make([]string, 0, len(device.Addresses))
		for _, address := range device.Addresses {
			if address.IP != nil {
				addresses = append(addresses, address.IP.String())
			}
		}

		interfaces = append(interfaces, model.PacketCaptureInterface{
			Name:        device.Name,
			Description: device.Description,
			Addresses:   addresses,
		})
	}

	return interfaces, nil
}

// Capture bir ağ arayüzünü canlı olarak dinler ve her paket çözümlendikçe
// onPacket callback'ini çağırır. ctx iptal edildiğinde açık olan pcap handle
// kapatılarak yakalama güvenli şekilde sonlandırılır.
func (s PacketCaptureService) Capture(ctx context.Context, input model.PacketCaptureInput, onPacket func(model.CapturedPacket)) error {
	if strings.TrimSpace(input.Interface) == "" {
		return errors.New("ağ arayüzü zorunludur")
	}

	maxPackets := input.MaxPackets
	if maxPackets <= 0 || maxPackets > s.maxPackets {
		maxPackets = s.maxPackets
	}

	handle, err := pcap.OpenLive(input.Interface, packetCaptureSnapLen, true, packetCaptureReadTimeout)
	if err != nil {
		return fmt.Errorf("ağ arayüzü açılamadı (yönetici yetkisi gerekebilir): %w", err)
	}

	var closeOnce sync.Once
	closeHandle := func() { closeOnce.Do(handle.Close) }
	defer closeHandle()

	if strings.TrimSpace(input.Filter) != "" {
		if err := handle.SetBPFFilter(input.Filter); err != nil {
			return fmt.Errorf("filtre ifadesi geçersiz: %w", err)
		}
	}

	go func() {
		<-ctx.Done()
		closeHandle()
	}()

	packetSource := gopacket.NewPacketSource(handle, handle.LinkType())
	packetSource.DecodeOptions = gopacket.DecodeOptions{Lazy: true, NoCopy: true}

	count := 0
	for packet := range packetSource.Packets() {
		count++
		onPacket(decodePacket(count, packet))

		if count >= maxPackets {
			return nil
		}
	}

	return ctx.Err()
}

func decodePacket(number int, packet gopacket.Packet) model.CapturedPacket {
	captured := model.CapturedPacket{
		Number:    number,
		Timestamp: packet.Metadata().Timestamp,
		Length:    packet.Metadata().Length,
		Protocol:  "Diğer",
	}

	for _, layer := range packet.Layers() {
		captured.Layers = append(captured.Layers, describeLayer(layer))
	}

	applyNetworkLayer(&captured, packet)
	applyTransportLayer(&captured, packet)
	captured.Info = buildPacketInfo(packet, captured)

	return captured
}

func describeLayer(layer gopacket.Layer) model.PacketLayer {
	switch v := layer.(type) {
	case *layers.Ethernet:
		return model.PacketLayer{
			Name: "Ethernet II",
			Details: map[string]string{
				"Kaynak MAC": v.SrcMAC.String(),
				"Hedef MAC":  v.DstMAC.String(),
				"Tür":        v.EthernetType.String(),
			},
		}
	case *layers.ARP:
		operation := "İstek"
		if v.Operation == layers.ARPReply {
			operation = "Yanıt"
		}
		return model.PacketLayer{
			Name: "ARP",
			Details: map[string]string{
				"İşlem":        operation,
				"Gönderen IP":  net.IP(v.SourceProtAddress).String(),
				"Gönderen MAC": net.HardwareAddr(v.SourceHwAddress).String(),
				"Hedef IP":     net.IP(v.DstProtAddress).String(),
				"Hedef MAC":    net.HardwareAddr(v.DstHwAddress).String(),
			},
		}
	case *layers.IPv4:
		return model.PacketLayer{
			Name: "IPv4",
			Details: map[string]string{
				"Kaynak IP":      v.SrcIP.String(),
				"Hedef IP":       v.DstIP.String(),
				"Protokol":       v.Protocol.String(),
				"TTL":            strconv.Itoa(int(v.TTL)),
				"Toplam Uzunluk": strconv.Itoa(int(v.Length)) + " bayt",
			},
		}
	case *layers.IPv6:
		return model.PacketLayer{
			Name: "IPv6",
			Details: map[string]string{
				"Kaynak IP":      v.SrcIP.String(),
				"Hedef IP":       v.DstIP.String(),
				"Sonraki Başlık": v.NextHeader.String(),
				"Hop Limit":      strconv.Itoa(int(v.HopLimit)),
			},
		}
	case *layers.TCP:
		return model.PacketLayer{
			Name: "TCP",
			Details: map[string]string{
				"Kaynak Port":    strconv.Itoa(int(v.SrcPort)),
				"Hedef Port":     strconv.Itoa(int(v.DstPort)),
				"Sıra No (Seq)":  strconv.FormatUint(uint64(v.Seq), 10),
				"Onay No (Ack)":  strconv.FormatUint(uint64(v.Ack), 10),
				"Pencere Boyutu": strconv.Itoa(int(v.Window)),
				"Bayraklar":      tcpFlagsString(v),
			},
		}
	case *layers.UDP:
		return model.PacketLayer{
			Name: "UDP",
			Details: map[string]string{
				"Kaynak Port": strconv.Itoa(int(v.SrcPort)),
				"Hedef Port":  strconv.Itoa(int(v.DstPort)),
				"Uzunluk":     strconv.Itoa(int(v.Length)) + " bayt",
			},
		}
	case *layers.ICMPv4:
		return model.PacketLayer{
			Name: "ICMPv4",
			Details: map[string]string{
				"Tür": v.TypeCode.String(),
			},
		}
	case *layers.ICMPv6:
		return model.PacketLayer{
			Name: "ICMPv6",
			Details: map[string]string{
				"Tür": v.TypeCode.String(),
			},
		}
	case *layers.DNS:
		kind := "Sorgu"
		if v.QR {
			kind = "Yanıt"
		}
		details := map[string]string{
			"Tür":         kind,
			"İşlem Kodu":  v.OpCode.String(),
			"Yanıt Kodu":  v.ResponseCode.String(),
			"Soru Sayısı": strconv.Itoa(len(v.Questions)),
		}
		if len(v.Questions) > 0 {
			details["Sorgu"] = string(v.Questions[0].Name)
		}
		return model.PacketLayer{Name: "DNS", Details: details}
	default:
		return model.PacketLayer{
			Name: layer.LayerType().String(),
			Details: map[string]string{
				"Uzunluk": strconv.Itoa(len(layer.LayerContents())) + " bayt",
			},
		}
	}
}

func applyNetworkLayer(captured *model.CapturedPacket, packet gopacket.Packet) {
	if ipv4Layer, ok := packet.Layer(layers.LayerTypeIPv4).(*layers.IPv4); ok {
		captured.SourceIP = ipv4Layer.SrcIP.String()
		captured.DestinationIP = ipv4Layer.DstIP.String()
		captured.Protocol = "IPv4"
		return
	}

	if ipv6Layer, ok := packet.Layer(layers.LayerTypeIPv6).(*layers.IPv6); ok {
		captured.SourceIP = ipv6Layer.SrcIP.String()
		captured.DestinationIP = ipv6Layer.DstIP.String()
		captured.Protocol = "IPv6"
		return
	}

	if arpLayer, ok := packet.Layer(layers.LayerTypeARP).(*layers.ARP); ok {
		captured.SourceIP = net.IP(arpLayer.SourceProtAddress).String()
		captured.DestinationIP = net.IP(arpLayer.DstProtAddress).String()
		captured.Protocol = "ARP"
	}
}

func applyTransportLayer(captured *model.CapturedPacket, packet gopacket.Packet) {
	if tcpLayer, ok := packet.Layer(layers.LayerTypeTCP).(*layers.TCP); ok {
		captured.SourcePort = int(tcpLayer.SrcPort)
		captured.DestinationPort = int(tcpLayer.DstPort)
		captured.Protocol = "TCP"
		return
	}

	if udpLayer, ok := packet.Layer(layers.LayerTypeUDP).(*layers.UDP); ok {
		captured.SourcePort = int(udpLayer.SrcPort)
		captured.DestinationPort = int(udpLayer.DstPort)
		captured.Protocol = "UDP"
		return
	}

	if packet.Layer(layers.LayerTypeICMPv4) != nil {
		captured.Protocol = "ICMPv4"
		return
	}

	if packet.Layer(layers.LayerTypeICMPv6) != nil {
		captured.Protocol = "ICMPv6"
	}
}

func buildPacketInfo(packet gopacket.Packet, captured model.CapturedPacket) string {
	if dnsLayer, ok := packet.Layer(layers.LayerTypeDNS).(*layers.DNS); ok {
		if len(dnsLayer.Questions) > 0 {
			kind := "sorgusu"
			if dnsLayer.QR {
				kind = "yanıtı"
			}
			return fmt.Sprintf("DNS %s: %s", kind, string(dnsLayer.Questions[0].Name))
		}
		return "DNS"
	}

	if tcpLayer, ok := packet.Layer(layers.LayerTypeTCP).(*layers.TCP); ok {
		return fmt.Sprintf("%d → %d [%s] Seq=%d Ack=%d Win=%d Len=%d",
			tcpLayer.SrcPort, tcpLayer.DstPort, tcpFlagsString(tcpLayer), tcpLayer.Seq, tcpLayer.Ack, tcpLayer.Window, len(tcpLayer.Payload))
	}

	if udpLayer, ok := packet.Layer(layers.LayerTypeUDP).(*layers.UDP); ok {
		return fmt.Sprintf("%d → %d Len=%d", udpLayer.SrcPort, udpLayer.DstPort, udpLayer.Length)
	}

	if icmpLayer, ok := packet.Layer(layers.LayerTypeICMPv4).(*layers.ICMPv4); ok {
		return fmt.Sprintf("ICMP %s", icmpLayer.TypeCode.String())
	}

	if icmpLayer, ok := packet.Layer(layers.LayerTypeICMPv6).(*layers.ICMPv6); ok {
		return fmt.Sprintf("ICMPv6 %s", icmpLayer.TypeCode.String())
	}

	if arpLayer, ok := packet.Layer(layers.LayerTypeARP).(*layers.ARP); ok {
		if arpLayer.Operation == layers.ARPRequest {
			return fmt.Sprintf("%s kime ait? %s adresine söyle", net.IP(arpLayer.DstProtAddress).String(), net.IP(arpLayer.SourceProtAddress).String())
		}
		return fmt.Sprintf("%s adresi %s adresindedir", net.IP(arpLayer.SourceProtAddress).String(), net.HardwareAddr(arpLayer.SourceHwAddress).String())
	}

	return fmt.Sprintf("%s paketi, %d bayt", captured.Protocol, captured.Length)
}

func tcpFlagsString(tcp *layers.TCP) string {
	flags := make([]string, 0, 8)
	if tcp.SYN {
		flags = append(flags, "SYN")
	}
	if tcp.ACK {
		flags = append(flags, "ACK")
	}
	if tcp.FIN {
		flags = append(flags, "FIN")
	}
	if tcp.RST {
		flags = append(flags, "RST")
	}
	if tcp.PSH {
		flags = append(flags, "PSH")
	}
	if tcp.URG {
		flags = append(flags, "URG")
	}
	if tcp.ECE {
		flags = append(flags, "ECE")
	}
	if tcp.CWR {
		flags = append(flags, "CWR")
	}
	if len(flags) == 0 {
		return "-"
	}
	return strings.Join(flags, ", ")
}
