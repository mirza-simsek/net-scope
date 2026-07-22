package model

import "time"

type PacketCaptureInterface struct {
	Name        string
	Description string
	Addresses   []string
}

type PacketCaptureInput struct {
	Interface  string
	Filter     string
	MaxPackets int
}

type PacketLayer struct {
	Name    string
	Details map[string]string
}

type CapturedPacket struct {
	Number          int
	Timestamp       time.Time
	SourceIP        string
	DestinationIP   string
	SourcePort      int
	DestinationPort int
	Protocol        string
	Length          int
	Info            string
	Layers          []PacketLayer
}
