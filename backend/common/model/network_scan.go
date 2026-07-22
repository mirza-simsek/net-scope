package model

import "time"

const (
	NetworkDeviceStatusActive     = "active"
	NetworkDeviceStatusNoResponse = "no_response"
	NetworkDeviceStatusError      = "error"
)

type NetworkScanInput struct {
	Range     string
	TimeoutMs int
}

type NetworkScanDevice struct {
	IP         string
	Hostname   string
	MACAddress string
	Vendor     string
	OpenPorts  []NetworkOpenPort
	Status     string
	Message    string
	Latency    time.Duration
	CheckedAt  time.Time
}

type NetworkOpenPort struct {
	Port    int
	Service string
}

type NetworkScanResult struct {
	Devices      []NetworkScanDevice
	ScannedCount int
	ActiveCount  int
	Duration     time.Duration
	ScannedAt    time.Time
}

type LocalNetworkResult struct {
	InterfaceName string
	IP            string
	CIDR          int
	Network       string
	Broadcast     string
	StartIP       string
	EndIP         string
	HostCount     int
	Limited       bool
}

type PingProbeResult struct {
	Status  string
	Message string
	Latency time.Duration
}

type PortProbeTarget struct {
	Port    int
	Service string
}
