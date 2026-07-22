package service

import (
	"context"
	"net"
	"testing"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
	"github.com/mirza-simsek/net-scope/backend/common/model"
)

func TestDecodePacketTCP(t *testing.T) {
	eth := &layers.Ethernet{
		SrcMAC:       net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55},
		DstMAC:       net.HardwareAddr{0x66, 0x77, 0x88, 0x99, 0xaa, 0xbb},
		EthernetType: layers.EthernetTypeIPv4,
	}
	ip := &layers.IPv4{
		Version:  4,
		IHL:      5,
		TTL:      64,
		Protocol: layers.IPProtocolTCP,
		SrcIP:    net.ParseIP("192.168.1.10").To4(),
		DstIP:    net.ParseIP("192.168.1.20").To4(),
	}
	tcp := &layers.TCP{
		SrcPort: 51000,
		DstPort: 443,
		Seq:     100,
		Ack:     200,
		Window:  65535,
		SYN:     true,
		ACK:     true,
	}
	if err := tcp.SetNetworkLayerForChecksum(ip); err != nil {
		t.Fatalf("checksum katmanı ayarlanamadı: %v", err)
	}

	buffer := gopacket.NewSerializeBuffer()
	opts := gopacket.SerializeOptions{ComputeChecksums: true, FixLengths: true}
	if err := gopacket.SerializeLayers(buffer, opts, eth, ip, tcp, gopacket.Payload([]byte("merhaba"))); err != nil {
		t.Fatalf("paket serileştirilemedi: %v", err)
	}

	packet := gopacket.NewPacket(buffer.Bytes(), layers.LayerTypeEthernet, gopacket.Default)
	captured := decodePacket(1, packet)

	if captured.SourceIP != "192.168.1.10" {
		t.Errorf("SourceIP = %q, want 192.168.1.10", captured.SourceIP)
	}
	if captured.DestinationIP != "192.168.1.20" {
		t.Errorf("DestinationIP = %q, want 192.168.1.20", captured.DestinationIP)
	}
	if captured.SourcePort != 51000 {
		t.Errorf("SourcePort = %d, want 51000", captured.SourcePort)
	}
	if captured.DestinationPort != 443 {
		t.Errorf("DestinationPort = %d, want 443", captured.DestinationPort)
	}
	if captured.Protocol != "TCP" {
		t.Errorf("Protocol = %q, want TCP", captured.Protocol)
	}
	if len(captured.Layers) != 4 {
		t.Errorf("Layers uzunluğu = %d, want 4 (Ethernet, IPv4, TCP, Payload)", len(captured.Layers))
	}
}

func TestTcpFlagsString(t *testing.T) {
	tests := []struct {
		name string
		tcp  layers.TCP
		want string
	}{
		{name: "bayrak yok", tcp: layers.TCP{}, want: "-"},
		{name: "sadece SYN", tcp: layers.TCP{SYN: true}, want: "SYN"},
		{name: "SYN ve ACK", tcp: layers.TCP{SYN: true, ACK: true}, want: "SYN, ACK"},
		{name: "ACK ve FIN", tcp: layers.TCP{FIN: true, ACK: true}, want: "ACK, FIN"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tcpFlagsString(&tt.tcp)
			if got != tt.want {
				t.Errorf("tcpFlagsString() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPacketCaptureServiceBosArayuz(t *testing.T) {
	svc := NewPacketCaptureService(0)

	err := svc.Capture(context.Background(), model.PacketCaptureInput{}, func(model.CapturedPacket) {})
	if err == nil {
		t.Fatal("boş arayüz için hata bekleniyordu")
	}
}
