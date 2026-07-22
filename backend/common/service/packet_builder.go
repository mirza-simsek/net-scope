package service

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math/rand"
	"net"
	"strings"
	"time"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
	"github.com/google/gopacket/pcap"
	"github.com/mirza-simsek/net-scope/backend/common/model"
)

const (
	packetBuilderSnapLen          = 65536
	packetBuilderARPTimeout       = 3 * time.Second
	packetBuilderARPRetryInterval = 400 * time.Millisecond
	packetBuilderMaxPayloadSize   = 1400
	packetBuilderMinRandomPort    = 1024
	packetBuilderMaxRandomPort    = 65535

	etherTypeIPv4 = 0x0800

	ipProtocolTCP = 6
	ipProtocolUDP = 17

	ethernetHeaderLen = 14
	ipv4HeaderLen     = 20
	udpHeaderLen      = 8
	tcpHeaderLen      = 20
	tcpWindowSize     = 65535
)

type IPacketBuilderService interface {
	ListInterfaces() ([]model.PacketBuilderInterface, error)
	ResolveMAC(ctx context.Context, input model.ResolveMacInput) (model.ResolveMacResult, error)
	BuildAndSend(ctx context.Context, input model.BuildPacketInput) (model.BuildPacketResult, error)
}

type PacketBuilderService struct{}

func NewPacketBuilderService() PacketBuilderService {
	return PacketBuilderService{}
}

func (PacketBuilderService) ListInterfaces() ([]model.PacketBuilderInterface, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("ağ arayüzleri listelenemedi: %w", err)
	}

	result := make([]model.PacketBuilderInterface, 0, len(interfaces))
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 || len(iface.HardwareAddr) == 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			ip, _, ok := interfaceIPv4Network(addr)
			if !ok {
				continue
			}

			result = append(result, model.PacketBuilderInterface{
				Name: iface.Name,
				IP:   ip.String(),
				MAC:  iface.HardwareAddr.String(),
			})
			break
		}
	}

	return result, nil
}

func (PacketBuilderService) ResolveMAC(ctx context.Context, input model.ResolveMacInput) (model.ResolveMacResult, error) {
	if strings.TrimSpace(input.Interface) == "" {
		return model.ResolveMacResult{}, errors.New("ağ arayüzü zorunludur")
	}

	dstIP := net.ParseIP(input.DestinationIP).To4()
	if dstIP == nil {
		return model.ResolveMacResult{}, errors.New("geçersiz hedef IP adresi")
	}

	mac, viaGateway, err := resolveDestinationMAC(ctx, input.Interface, dstIP)
	if err != nil {
		return model.ResolveMacResult{}, err
	}

	return model.ResolveMacResult{MACAddress: mac.String(), ViaGateway: viaGateway}, nil
}

// BuildAndSend TCP ya da UDP paketini inşa edip gönderir. Ethernet/IPv4/TCP/UDP
// header'larındaki her alan (uzunluk, flag byte'ı, checksum) encoding/binary
// ile elle yazılır; checksum'lar RFC 1071'deki "one's complement toplamı"
// algoritmasıyla elle hesaplanır (bkz. checksum16) — gopacket'ın SerializeLayers/
// ComputeChecksums/FixLengths gibi hazır araçları KULLANILMAZ.
// Kaynak IP/MAC her zaman seçilen arayüzden alınır; kullanıcı bunları override edemez (spoofing riski).
func (PacketBuilderService) BuildAndSend(ctx context.Context, input model.BuildPacketInput) (model.BuildPacketResult, error) {
	if strings.TrimSpace(input.Interface) == "" {
		return model.BuildPacketResult{}, errors.New("ağ arayüzü zorunludur")
	}
	if input.Protocol != model.PacketBuilderProtocolTCP && input.Protocol != model.PacketBuilderProtocolUDP {
		return model.BuildPacketResult{}, errors.New("protokol 'tcp' ya da 'udp' olmalıdır")
	}
	dstIP := net.ParseIP(input.DestinationIP).To4()
	if dstIP == nil {
		return model.BuildPacketResult{}, errors.New("geçersiz hedef IP adresi")
	}
	if input.DestinationPort < 1 || input.DestinationPort > 65535 {
		return model.BuildPacketResult{}, errors.New("hedef port 1 ile 65535 arasında olmalıdır")
	}
	if len(input.Payload) > packetBuilderMaxPayloadSize {
		return model.BuildPacketResult{}, fmt.Errorf("payload en fazla %d bayt olabilir", packetBuilderMaxPayloadSize)
	}

	srcIP, srcMAC, _, err := interfaceIPMACAndNetwork(input.Interface)
	if err != nil {
		return model.BuildPacketResult{}, fmt.Errorf("arayüz bulunamadı: %w", err)
	}

	var dstMAC net.HardwareAddr
	viaGateway := false
	if strings.TrimSpace(input.DestinationMAC) != "" {
		dstMAC, err = net.ParseMAC(input.DestinationMAC)
		if err != nil {
			return model.BuildPacketResult{}, errors.New("geçersiz hedef MAC adresi")
		}
	} else {
		dstMAC, viaGateway, err = resolveDestinationMAC(ctx, input.Interface, dstIP)
		if err != nil {
			return model.BuildPacketResult{}, fmt.Errorf("hedef MAC çözülemedi: %w", err)
		}
	}

	srcPort := input.SourcePort
	if srcPort == 0 {
		srcPort = randomPort()
	} else if srcPort < 1 || srcPort > 65535 {
		return model.BuildPacketResult{}, errors.New("kaynak port 1 ile 65535 arasında olmalıdır")
	}

	payload := []byte(input.Payload)

	var raw []byte
	if input.Protocol == model.PacketBuilderProtocolTCP {
		seq := input.Sequence
		if seq == 0 {
			seq = rand.Uint32()
		}
		raw = buildTCPPacket(srcMAC, dstMAC, srcIP, dstIP, uint16(srcPort), uint16(input.DestinationPort), input.Flags, seq, input.Acknowledgment, payload)
	} else {
		raw = buildUDPPacket(srcMAC, dstMAC, srcIP, dstIP, uint16(srcPort), uint16(input.DestinationPort), payload)
	}

	handle, err := pcap.OpenLive(input.Interface, packetBuilderSnapLen, false, pcap.BlockForever)
	if err != nil {
		return model.BuildPacketResult{}, fmt.Errorf("ağ arayüzü açılamadı (yönetici yetkisi gerekebilir): %w", err)
	}
	defer handle.Close()

	if err := handle.WritePacketData(raw); err != nil {
		return model.BuildPacketResult{}, fmt.Errorf("paket gönderilemedi: %w", err)
	}

	return model.BuildPacketResult{
		SourceIP:       srcIP.String(),
		SourcePort:     srcPort,
		DestinationMAC: dstMAC.String(),
		ViaGateway:     viaGateway,
		Length:         len(raw),
		HexDump:        hexDump(raw),
		Summary:        summarizePacket(input.Protocol, srcIP, dstIP, srcPort, input.DestinationPort, len(raw)),
		SentAt:         time.Now(),
	}, nil
}

func interfaceIPMACAndNetwork(ifaceName string) (net.IP, net.HardwareAddr, *net.IPNet, error) {
	iface, err := net.InterfaceByName(ifaceName)
	if err != nil {
		return nil, nil, nil, err
	}

	addrs, err := iface.Addrs()
	if err != nil {
		return nil, nil, nil, err
	}

	for _, addr := range addrs {
		ip, ipNet, ok := interfaceIPv4Network(addr)
		if ok {
			return ip, iface.HardwareAddr, ipNet, nil
		}
	}

	return nil, nil, nil, errors.New("arayüzün IPv4 adresi bulunamadı")
}

// resolveDestinationMAC hedef IP aynı subnet'teyse doğrudan, değilse
// varsayılan gateway üzerinden ARP ile hedef MAC adresini çözer.
func resolveDestinationMAC(ctx context.Context, ifaceName string, dstIP net.IP) (net.HardwareAddr, bool, error) {
	srcIP, srcMAC, ipNet, err := interfaceIPMACAndNetwork(ifaceName)
	if err != nil {
		return nil, false, fmt.Errorf("arayüz bulunamadı: %w", err)
	}

	targetIP := dstIP
	viaGateway := false

	if ipNet == nil || !ipNet.Contains(dstIP) {
		gateway, err := getDefaultGateway(ifaceName)
		if err != nil {
			return nil, false, fmt.Errorf("gateway bulunamadı: %w", err)
		}
		targetIP = gateway
		viaGateway = true
	}

	mac, err := arpRequest(ctx, ifaceName, srcMAC, srcIP, targetIP)
	if err != nil {
		return nil, false, err
	}

	return mac, viaGateway, nil
}

// arpRequest verilen IP'ye ARP request gönderip cevabı bekler.
func arpRequest(ctx context.Context, ifaceName string, srcMAC net.HardwareAddr, srcIP, targetIP net.IP) (net.HardwareAddr, error) {
	inactive, err := pcap.NewInactiveHandle(ifaceName)
	if err != nil {
		return nil, fmt.Errorf("ağ arayüzü açılamadı (yönetici yetkisi gerekebilir): %w", err)
	}
	defer inactive.CleanUp()

	_ = inactive.SetSnapLen(packetBuilderSnapLen)
	_ = inactive.SetPromisc(true)
	_ = inactive.SetTimeout(packetBuilderARPRetryInterval)
	// Immediate mode olmadan libpcap gelen paketleri kendi tamponunda
	// (buffer dolana ya da timeout'a kadar) bekletebiliyor; bu da ARP
	// cevabının saniyelerce gecikmeli teslim edilmesine (ya da zaman
	// aşımına uğramasına) yol açıyordu.
	if err := inactive.SetImmediateMode(true); err != nil {
		return nil, fmt.Errorf("immediate mode ayarlanamadı: %w", err)
	}

	handle, err := inactive.Activate()
	if err != nil {
		return nil, fmt.Errorf("ağ arayüzü açılamadı (yönetici yetkisi gerekebilir): %w", err)
	}
	defer handle.Close()

	if err := handle.SetBPFFilter("arp"); err != nil {
		return nil, err
	}

	eth := &layers.Ethernet{
		SrcMAC:       srcMAC,
		DstMAC:       net.HardwareAddr{0xff, 0xff, 0xff, 0xff, 0xff, 0xff},
		EthernetType: layers.EthernetTypeARP,
	}
	arp := &layers.ARP{
		AddrType:          layers.LinkTypeEthernet,
		Protocol:          layers.EthernetTypeIPv4,
		HwAddressSize:     6,
		ProtAddressSize:   4,
		Operation:         layers.ARPRequest,
		SourceHwAddress:   srcMAC,
		SourceProtAddress: srcIP.To4(),
		DstHwAddress:      net.HardwareAddr{0, 0, 0, 0, 0, 0},
		DstProtAddress:    targetIP.To4(),
	}

	buf := gopacket.NewSerializeBuffer()
	opts := gopacket.SerializeOptions{FixLengths: true, ComputeChecksums: true}
	if err := gopacket.SerializeLayers(buf, opts, eth, arp); err != nil {
		return nil, err
	}
	requestBytes := buf.Bytes()

	if err := handle.WritePacketData(requestBytes); err != nil {
		return nil, err
	}

	packetSource := gopacket.NewPacketSource(handle, handle.LinkType())
	packets := packetSource.Packets()
	deadline := time.After(packetBuilderARPTimeout)

	// Wi-Fi gibi arayüzlerde tek seferlik ARP isteği kaybolabiliyor;
	// cevap gelene ya da süre dolana kadar kısa aralıklarla tekrar gönderilir.
	retry := time.NewTicker(packetBuilderARPRetryInterval)
	defer retry.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-retry.C:
			_ = handle.WritePacketData(requestBytes)
		case packet, ok := <-packets:
			if !ok {
				return nil, errors.New("ARP zaman aşımına uğradı, hedef MAC bulunamadı")
			}
			arpLayer, ok := packet.Layer(layers.LayerTypeARP).(*layers.ARP)
			if !ok {
				continue
			}
			if arpLayer.Operation == layers.ARPReply && net.IP(arpLayer.SourceProtAddress).Equal(targetIP.To4()) {
				return net.HardwareAddr(arpLayer.SourceHwAddress), nil
			}
		case <-deadline:
			return nil, errors.New("ARP zaman aşımına uğradı, hedef MAC bulunamadı")
		}
	}
}

// ---- Elle header inşası ve checksum hesaplama ----
//
// Aşağıdaki fonksiyonlar gopacket/layers'ın SerializeLayers +
// ComputeChecksums/FixLengths gibi hazır araçlarını KULLANMAZ; her header
// alanı encoding/binary ile elle byte dizisine yazılır, checksum'lar RFC
// 1071'deki "one's complement toplamı" algoritmasıyla elle hesaplanır.

// buildEthernetHeader 14 baytlık Ethernet II başlığını inşa eder:
// [0:6]=hedef MAC [6:12]=kaynak MAC [12:14]=EtherType
func buildEthernetHeader(dstMAC, srcMAC net.HardwareAddr, etherType uint16) []byte {
	header := make([]byte, ethernetHeaderLen)
	copy(header[0:6], dstMAC)
	copy(header[6:12], srcMAC)
	binary.BigEndian.PutUint16(header[12:14], etherType)
	return header
}

// buildIPv4Header 20 baytlık (opsiyonsuz) IPv4 başlığını inşa eder ve
// header checksum'ını (sadece IP header üzerinden, RFC 791) elle hesaplar.
func buildIPv4Header(srcIP, dstIP net.IP, protocol byte, upperLayerLength int) []byte {
	header := make([]byte, ipv4HeaderLen)
	header[0] = 0x45                                                                // Version=4 (üst nibble), IHL=5 -> 5*4=20 bayt (alt nibble)
	header[1] = 0x00                                                                // Type of Service
	binary.BigEndian.PutUint16(header[2:4], uint16(ipv4HeaderLen+upperLayerLength)) // Total Length
	binary.BigEndian.PutUint16(header[4:6], uint16(rand.Intn(1<<16)))               // Identification
	binary.BigEndian.PutUint16(header[6:8], 0)                                      // Flags + Fragment Offset
	header[8] = 64                                                                  // TTL
	header[9] = protocol                                                            // Protocol (TCP=6, UDP=17)
	binary.BigEndian.PutUint16(header[10:12], 0)                                    // Header Checksum (önce sıfırlanır)
	copy(header[12:16], srcIP.To4())
	copy(header[16:20], dstIP.To4())

	binary.BigEndian.PutUint16(header[10:12], checksum16(header))
	return header
}

// pseudoHeader, TCP/UDP checksum hesabında kullanılan 12 baytlık IPv4
// pseudo-header'ı üretir (RFC 793 / RFC 768): kaynak IP + hedef IP +
// sıfır dolgu + protokol + üst katman uzunluğu.
func pseudoHeader(srcIP, dstIP net.IP, protocol byte, upperLayerLength int) []byte {
	header := make([]byte, 12)
	copy(header[0:4], srcIP.To4())
	copy(header[4:8], dstIP.To4())
	header[8] = 0
	header[9] = protocol
	binary.BigEndian.PutUint16(header[10:12], uint16(upperLayerLength))
	return header
}

// transportChecksum, pseudo-header + üst katman header'ı + payload'ı art
// arda birleştirip checksum'ı hesaplar; TCP ve UDP aynı mantığı kullanır.
func transportChecksum(srcIP, dstIP net.IP, protocol byte, header, payload []byte) uint16 {
	length := len(header) + len(payload)

	data := make([]byte, 0, 12+length)
	data = append(data, pseudoHeader(srcIP, dstIP, protocol, length)...)
	data = append(data, header...)
	data = append(data, payload...)

	return checksum16(data)
}

// buildUDPHeader 8 baytlık UDP başlığını inşa eder; checksum, pseudo-header +
// UDP header + payload üzerinden elle hesaplanır (RFC 768).
func buildUDPHeader(srcIP, dstIP net.IP, srcPort, dstPort uint16, payload []byte) []byte {
	length := udpHeaderLen + len(payload)

	header := make([]byte, udpHeaderLen)
	binary.BigEndian.PutUint16(header[0:2], srcPort)
	binary.BigEndian.PutUint16(header[2:4], dstPort)
	binary.BigEndian.PutUint16(header[4:6], uint16(length))
	binary.BigEndian.PutUint16(header[6:8], 0) // Checksum (önce sıfırlanır)

	checksumValue := transportChecksum(srcIP, dstIP, ipProtocolUDP, header, payload)
	if checksumValue == 0 {
		checksumValue = 0xFFFF // RFC 768: hesaplanan checksum 0 çıkarsa 0xFFFF olarak gönderilir
	}
	binary.BigEndian.PutUint16(header[6:8], checksumValue)

	return header
}

// buildTCPHeader 20 baytlık (opsiyonsuz) TCP başlığını inşa eder; flag byte'ı
// ve checksum (pseudo-header + TCP header + payload) elle hesaplanır.
func buildTCPHeader(srcIP, dstIP net.IP, srcPort, dstPort uint16, seq, ack uint32, flags model.TCPFlags, window uint16, payload []byte) []byte {
	header := make([]byte, tcpHeaderLen)
	binary.BigEndian.PutUint16(header[0:2], srcPort)
	binary.BigEndian.PutUint16(header[2:4], dstPort)
	binary.BigEndian.PutUint32(header[4:8], seq)
	binary.BigEndian.PutUint32(header[8:12], ack)
	header[12] = (tcpHeaderLen / 4) << 4 // Data Offset=5 (32-bit kelime), Reserved=0

	var flagByte byte
	if flags.FIN {
		flagByte |= 0x01
	}
	if flags.SYN {
		flagByte |= 0x02
	}
	if flags.RST {
		flagByte |= 0x04
	}
	if flags.PSH {
		flagByte |= 0x08
	}
	if flags.ACK {
		flagByte |= 0x10
	}
	header[13] = flagByte

	binary.BigEndian.PutUint16(header[14:16], window)
	binary.BigEndian.PutUint16(header[16:18], 0) // Checksum (önce sıfırlanır)
	binary.BigEndian.PutUint16(header[18:20], 0) // Urgent Pointer

	binary.BigEndian.PutUint16(header[16:18], transportChecksum(srcIP, dstIP, ipProtocolTCP, header, payload))
	return header
}

// checksum16, RFC 1071'de tanımlı "one's complement toplamı" algoritmasıdır:
// veriyi 16 bitlik kelimelere böl, topla, taşan biti başa ekle (carry),
// sonucun birin tümleyenini al.
func checksum16(data []byte) uint16 {
	var sum uint32

	length := len(data)
	for i := 0; i+1 < length; i += 2 {
		sum += uint32(data[i])<<8 | uint32(data[i+1])
	}
	if length%2 == 1 {
		sum += uint32(data[length-1]) << 8
	}

	for sum>>16 != 0 {
		sum = (sum & 0xFFFF) + (sum >> 16)
	}

	return ^uint16(sum)
}

// assemblePacket, Ethernet + IPv4 + (TCP ya da UDP) header'larını ve payload'ı
// sırayla tek bir byte dizisinde birleştirir.
func assemblePacket(ethHeader, ipHeader, transportHeader, payload []byte) []byte {
	packet := make([]byte, 0, len(ethHeader)+len(ipHeader)+len(transportHeader)+len(payload))
	packet = append(packet, ethHeader...)
	packet = append(packet, ipHeader...)
	packet = append(packet, transportHeader...)
	packet = append(packet, payload...)
	return packet
}

// buildUDPPacket Ethernet + IPv4 + UDP + payload'dan oluşan ham paketi,
// tüm header'ları ve checksum'ları elle hesaplayarak inşa eder.
func buildUDPPacket(srcMAC, dstMAC net.HardwareAddr, srcIP, dstIP net.IP, srcPort, dstPort uint16, payload []byte) []byte {
	udpHeader := buildUDPHeader(srcIP, dstIP, srcPort, dstPort, payload)
	ipHeader := buildIPv4Header(srcIP, dstIP, ipProtocolUDP, len(udpHeader)+len(payload))
	ethHeader := buildEthernetHeader(dstMAC, srcMAC, etherTypeIPv4)
	return assemblePacket(ethHeader, ipHeader, udpHeader, payload)
}

// buildTCPPacket Ethernet + IPv4 + TCP + payload'dan oluşan ham paketi,
// tüm header'ları ve checksum'ları elle hesaplayarak inşa eder.
func buildTCPPacket(srcMAC, dstMAC net.HardwareAddr, srcIP, dstIP net.IP, srcPort, dstPort uint16, flags model.TCPFlags, seq, ack uint32, payload []byte) []byte {
	tcpHeader := buildTCPHeader(srcIP, dstIP, srcPort, dstPort, seq, ack, flags, tcpWindowSize, payload)
	ipHeader := buildIPv4Header(srcIP, dstIP, ipProtocolTCP, len(tcpHeader)+len(payload))
	ethHeader := buildEthernetHeader(dstMAC, srcMAC, etherTypeIPv4)
	return assemblePacket(ethHeader, ipHeader, tcpHeader, payload)
}

func randomPort() int {
	return packetBuilderMinRandomPort + rand.Intn(packetBuilderMaxRandomPort-packetBuilderMinRandomPort)
}

func summarizePacket(protocol string, srcIP, dstIP net.IP, srcPort, dstPort, length int) string {
	return fmt.Sprintf("%s %s:%d -> %s:%d len=%d", strings.ToUpper(protocol), srcIP, srcPort, dstIP, dstPort, length)
}

// hexDump, ham byte dizisini "offset  hex bytes  |ascii|" formatında,
// satır başına 16 bayt olacak şekilde elle biçimlendirir.
func hexDump(data []byte) string {
	var b strings.Builder

	for offset := 0; offset < len(data); offset += 16 {
		end := min(offset+16, len(data))
		line := data[offset:end]

		_, _ = fmt.Fprintf(&b, "%08x  ", offset)
		for i := range 16 {
			if i < len(line) {
				_, _ = fmt.Fprintf(&b, "%02x ", line[i])
			} else {
				b.WriteString("   ")
			}
			if i == 7 {
				b.WriteByte(' ')
			}
		}

		b.WriteString(" |")
		for _, c := range line {
			if c >= 32 && c <= 126 {
				b.WriteByte(c)
			} else {
				b.WriteByte('.')
			}
		}
		b.WriteString("|\n")
	}

	return b.String()
}
