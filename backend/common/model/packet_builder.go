package model

import "time"

const (
	PacketBuilderProtocolTCP = "tcp"
	PacketBuilderProtocolUDP = "udp"
)

type PacketBuilderInterface struct {
	Name string
	IP   string
	MAC  string
}

type ResolveMacInput struct {
	Interface     string
	DestinationIP string
}

type ResolveMacResult struct {
	MACAddress string
	ViaGateway bool
}

type TCPFlags struct {
	SYN bool
	ACK bool
	FIN bool
	RST bool
	PSH bool
}

type BuildPacketInput struct {
	Interface       string
	Protocol        string
	DestinationIP   string
	DestinationPort int
	Payload         string
	Flags           TCPFlags
	SourcePort      int
	DestinationMAC  string
	Sequence        uint32
	Acknowledgment  uint32
}

type BuildPacketResult struct {
	SourceIP       string
	SourcePort     int
	DestinationMAC string
	ViaGateway     bool
	Length         int
	HexDump        string
	Summary        string
	SentAt         time.Time
}
