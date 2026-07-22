package viewmodel

import (
	"errors"
	"strings"
	"time"

	"github.com/mirza-simsek/net-scope/backend/common/model"
)

type NetworkScanRequest struct {
	Range     string `json:"range"`
	TimeoutMs int    `json:"timeoutMs"`
}

func (r NetworkScanRequest) Validate() error {
	if strings.TrimSpace(r.Range) == "" {
		return errors.New("taranacak IP aralığı zorunludur")
	}
	return nil
}

func (r NetworkScanRequest) ToServiceInput() model.NetworkScanInput {
	return model.NetworkScanInput{
		Range:     r.Range,
		TimeoutMs: r.TimeoutMs,
	}
}

type NetworkScanResponse struct {
	Success      bool                        `json:"success"`
	ScannedCount int                         `json:"scannedCount"`
	ActiveCount  int                         `json:"activeCount"`
	DurationMs   int64                       `json:"durationMs"`
	ScannedAt    string                      `json:"scannedAt"`
	Devices      []NetworkScanDeviceResponse `json:"devices"`
}

type NetworkScanDeviceResponse struct {
	IP         string                    `json:"ip"`
	Hostname   string                    `json:"hostname"`
	MACAddress string                    `json:"macAddress"`
	Vendor     string                    `json:"vendor"`
	OpenPorts  []NetworkOpenPortResponse `json:"openPorts"`
	Status     string                    `json:"status"`
	Message    string                    `json:"message"`
	LatencyMs  *int64                    `json:"latencyMs"`
	CheckedAt  string                    `json:"checkedAt"`
}

type NetworkOpenPortResponse struct {
	Port    int    `json:"port"`
	Service string `json:"service"`
}

type LocalNetworkResponse struct {
	Success       bool   `json:"success"`
	InterfaceName string `json:"interfaceName"`
	IP            string `json:"ip"`
	CIDR          int    `json:"cidr"`
	Network       string `json:"network"`
	Broadcast     string `json:"broadcast"`
	StartIP       string `json:"startIp"`
	EndIP         string `json:"endIp"`
	HostCount     int    `json:"hostCount"`
	Limited       bool   `json:"limited"`
}

func NewNetworkScanResponse(result model.NetworkScanResult) NetworkScanResponse {
	devices := make([]NetworkScanDeviceResponse, 0, len(result.Devices))
	for _, device := range result.Devices {
		devices = append(devices, NewNetworkScanDeviceResponse(device))
	}

	return NetworkScanResponse{
		Success:      true,
		ScannedCount: result.ScannedCount,
		ActiveCount:  result.ActiveCount,
		DurationMs:   result.Duration.Milliseconds(),
		ScannedAt:    result.ScannedAt.UTC().Format(time.RFC3339),
		Devices:      devices,
	}
}

func NewLocalNetworkResponse(result model.LocalNetworkResult) LocalNetworkResponse {
	return LocalNetworkResponse{
		Success:       true,
		InterfaceName: result.InterfaceName,
		IP:            result.IP,
		CIDR:          result.CIDR,
		Network:       result.Network,
		Broadcast:     result.Broadcast,
		StartIP:       result.StartIP,
		EndIP:         result.EndIP,
		HostCount:     result.HostCount,
		Limited:       result.Limited,
	}
}

func NewNetworkScanDeviceResponse(device model.NetworkScanDevice) NetworkScanDeviceResponse {
	var latencyMs *int64
	if device.Latency > 0 {
		value := device.Latency.Milliseconds()
		latencyMs = &value
	}

	openPorts := make([]NetworkOpenPortResponse, 0, len(device.OpenPorts))
	for _, port := range device.OpenPorts {
		openPorts = append(openPorts, NetworkOpenPortResponse{
			Port:    port.Port,
			Service: port.Service,
		})
	}

	return NetworkScanDeviceResponse{
		IP:         device.IP,
		Hostname:   device.Hostname,
		MACAddress: device.MACAddress,
		Vendor:     device.Vendor,
		OpenPorts:  openPorts,
		Status:     device.Status,
		Message:    device.Message,
		LatencyMs:  latencyMs,
		CheckedAt:  device.CheckedAt.UTC().Format(time.RFC3339),
	}
}
