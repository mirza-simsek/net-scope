package service

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/mirza-simsek/net-scope/backend/common/model"
)

type fakePinger struct {
	responses map[string]model.PingProbeResult
}

func (f fakePinger) Ping(_ context.Context, target string, _ time.Duration) model.PingProbeResult {
	if response, ok := f.responses[target]; ok {
		return response
	}

	return model.PingProbeResult{
		Status:  model.NetworkDeviceStatusNoResponse,
		Message: "no ping reply",
	}
}

type fakeResolver struct {
	names map[string][]string
}

func (f fakeResolver) LookupAddr(_ context.Context, address string) ([]string, error) {
	names, ok := f.names[address]
	if !ok {
		return nil, errors.New("not found")
	}

	return names, nil
}

type fakeARPProvider struct {
	macByIP map[string]string
}

func (f fakeARPProvider) Read(_ context.Context) (map[string]string, error) {
	return f.macByIP, nil
}

type fakePortProber struct {
	openPorts map[string][]model.NetworkOpenPort
}

func (f fakePortProber) Probe(_ context.Context, target string, _ []model.PortProbeTarget, _ time.Duration) []model.NetworkOpenPort {
	return f.openPorts[target]
}

func TestNetworkScanServiceScanReturnsOrderedResults(t *testing.T) {
	service := newNetworkScanService(
		time.Second,
		10,
		2,
		fakePinger{responses: map[string]model.PingProbeResult{
			"192.168.1.1": {
				Status:  model.NetworkDeviceStatusActive,
				Message: "ping reply received",
				Latency: 3 * time.Millisecond,
			},
			"192.168.1.2": {
				Status:  model.NetworkDeviceStatusNoResponse,
				Message: "no ping reply",
			},
			"192.168.1.3": {
				Status:  model.NetworkDeviceStatusActive,
				Message: "ping reply received",
				Latency: 8 * time.Millisecond,
			},
		}},
		fakeResolver{names: map[string][]string{
			"192.168.1.1": {"router.local."},
			"192.168.1.3": {"printer.local."},
		}},
		fakeARPProvider{macByIP: map[string]string{
			"192.168.1.1": "AA:BB:CC:DD:EE:01",
			"192.168.1.3": "AA:BB:CC:DD:EE:03",
		}},
		fakePortProber{openPorts: map[string][]model.NetworkOpenPort{
			"192.168.1.1": {
				{Port: 80, Service: "HTTP"},
				{Port: 443, Service: "HTTPS"},
			},
			"192.168.1.3": {
				{Port: 9100, Service: "Printer"},
			},
		}},
	)

	result, err := service.Scan(context.Background(), model.NetworkScanInput{
		Range:     "192.168.1.1-192.168.1.3",
		TimeoutMs: 1000,
	})
	if err != nil {
		t.Fatalf("Scan returned error: %v", err)
	}

	if result.ScannedCount != 3 {
		t.Fatalf("ScannedCount = %d, want 3", result.ScannedCount)
	}
	if result.ActiveCount != 2 {
		t.Fatalf("ActiveCount = %d, want 2", result.ActiveCount)
	}

	assertDevice(t, result.Devices[0], "192.168.1.1", model.NetworkDeviceStatusActive, "router.local", "AA:BB:CC:DD:EE:01", 2, 3*time.Millisecond)
	assertDevice(t, result.Devices[1], "192.168.1.2", model.NetworkDeviceStatusNoResponse, "", "", 0, 0)
	assertDevice(t, result.Devices[2], "192.168.1.3", model.NetworkDeviceStatusActive, "printer.local", "AA:BB:CC:DD:EE:03", 1, 8*time.Millisecond)
}

func TestNetworkScanServiceRejectsTooLargeRange(t *testing.T) {
	service := newNetworkScanService(time.Second, 2, 1, fakePinger{}, fakeResolver{}, fakeARPProvider{}, fakePortProber{})

	_, err := service.Scan(context.Background(), model.NetworkScanInput{
		Range: "192.168.1.1-192.168.1.3",
	})
	if err == nil {
		t.Fatal("Scan returned nil error, want range limit error")
	}
}

func TestNetworkScanServiceScanSupportsMultipleRangesAndDedupes(t *testing.T) {
	service := newNetworkScanService(
		time.Second,
		10,
		2,
		fakePinger{responses: map[string]model.PingProbeResult{
			"192.168.1.1": {Status: model.NetworkDeviceStatusActive, Message: "ping reply received"},
			"192.168.1.5": {Status: model.NetworkDeviceStatusActive, Message: "ping reply received"},
		}},
		fakeResolver{},
		fakeARPProvider{},
		fakePortProber{},
	)

	result, err := service.Scan(context.Background(), model.NetworkScanInput{
		Range: "192.168.1.1, 192.168.1.1-3, 192.168.1.5",
	})
	if err != nil {
		t.Fatalf("Scan returned error: %v", err)
	}

	if result.ScannedCount != 4 {
		t.Fatalf("ScannedCount = %d, want 4 (deduplicated)", result.ScannedCount)
	}

	wantIPs := []string{"192.168.1.1", "192.168.1.2", "192.168.1.3", "192.168.1.5"}
	for i, device := range result.Devices {
		if device.IP != wantIPs[i] {
			t.Fatalf("Devices[%d].IP = %q, want %q", i, device.IP, wantIPs[i])
		}
	}
}

func TestParseARPTable(t *testing.T) {
	output := `? (192.168.1.1) at aa:bb:cc:dd:ee:ff on en0 ifscope [ethernet]
? (192.168.1.20) at 11-22-33-44-55-66 on en0 ifscope [ethernet]
? (192.168.1.30) at (incomplete) on en0 ifscope [ethernet]`

	got := parseARPTable(output)
	if got["192.168.1.1"] != "AA:BB:CC:DD:EE:FF" {
		t.Fatalf("MAC for 192.168.1.1 = %q, want AA:BB:CC:DD:EE:FF", got["192.168.1.1"])
	}
	if got["192.168.1.20"] != "11:22:33:44:55:66" {
		t.Fatalf("MAC for 192.168.1.20 = %q, want 11:22:33:44:55:66", got["192.168.1.20"])
	}
	if _, ok := got["192.168.1.30"]; ok {
		t.Fatal("incomplete ARP entry should not be included")
	}
}

func TestParseIPTokenRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		token string
	}{
		{name: "invalid start", token: "192.168.1-192.168.1.2"},
		{name: "invalid end", token: "192.168.1.1-example.com"},
		{name: "start after end", token: "192.168.1.10-192.168.1.1"},
		{name: "shorthand out of range", token: "192.168.1.1-300"},
		{name: "shorthand start after end", token: "192.168.1.10-1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, _, err := parseIPToken(tt.token); err == nil {
				t.Fatal("parseIPToken returned nil error, want error")
			}
		})
	}
}

func TestParseIPTokenSupportsShorthandLastOctetRange(t *testing.T) {
	start, end, err := parseIPToken("192.168.1.1-50")
	if err != nil {
		t.Fatalf("parseIPToken returned error: %v", err)
	}

	if uint32ToIPv4(start).String() != "192.168.1.1" {
		t.Fatalf("start = %s, want 192.168.1.1", uint32ToIPv4(start))
	}
	if uint32ToIPv4(end).String() != "192.168.1.50" {
		t.Fatalf("end = %s, want 192.168.1.50", uint32ToIPv4(end))
	}
}

func TestParseIPQueryRejectsRangeLargerThanMaxHosts(t *testing.T) {
	if _, err := parseIPQuery("192.168.1.1-192.168.5.255", 10); err == nil {
		t.Fatal("parseIPQuery returned nil error, want range limit error")
	}
}

func TestParsePingLatency(t *testing.T) {
	tests := []struct {
		name   string
		output string
		want   time.Duration
	}{
		{
			name:   "linux or darwin decimal",
			output: "64 bytes from 192.168.1.1: icmp_seq=1 ttl=64 time=1.23 ms",
			want:   1230 * time.Microsecond,
		},
		{
			name:   "less than one millisecond",
			output: "64 bytes from 192.168.1.1: icmp_seq=1 ttl=64 time<1ms",
			want:   time.Millisecond,
		},
		{
			name:   "comma decimal",
			output: "Reply from 192.168.1.1: bytes=32 time=1,5ms TTL=64",
			want:   1500 * time.Microsecond,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parsePingLatency(tt.output)
			if got != tt.want {
				t.Fatalf("parsePingLatency() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestLocalNetworkFromIPNetReturnsUsableRange(t *testing.T) {
	_, ipNet, err := net.ParseCIDR("192.168.1.42/24")
	if err != nil {
		t.Fatalf("ParseCIDR returned error: %v", err)
	}

	result, err := localNetworkFromIPNet("en0", net.ParseIP("192.168.1.42"), ipNet, 1024)
	if err != nil {
		t.Fatalf("localNetworkFromIPNet returned error: %v", err)
	}

	if result.InterfaceName != "en0" {
		t.Fatalf("InterfaceName = %q, want en0", result.InterfaceName)
	}
	if result.IP != "192.168.1.42" {
		t.Fatalf("IP = %q, want 192.168.1.42", result.IP)
	}
	if result.CIDR != 24 {
		t.Fatalf("CIDR = %d, want 24", result.CIDR)
	}
	if result.Network != "192.168.1.0" {
		t.Fatalf("Network = %q, want 192.168.1.0", result.Network)
	}
	if result.Broadcast != "192.168.1.255" {
		t.Fatalf("Broadcast = %q, want 192.168.1.255", result.Broadcast)
	}
	if result.StartIP != "192.168.1.1" {
		t.Fatalf("StartIP = %q, want 192.168.1.1", result.StartIP)
	}
	if result.EndIP != "192.168.1.254" {
		t.Fatalf("EndIP = %q, want 192.168.1.254", result.EndIP)
	}
	if result.HostCount != 254 {
		t.Fatalf("HostCount = %d, want 254", result.HostCount)
	}
	if result.Limited {
		t.Fatal("Limited = true, want false")
	}
}

func TestLocalNetworkFromIPNetLimitsLargeRangeToLocalClassCWindow(t *testing.T) {
	_, ipNet, err := net.ParseCIDR("10.20.30.40/16")
	if err != nil {
		t.Fatalf("ParseCIDR returned error: %v", err)
	}

	result, err := localNetworkFromIPNet("en0", net.ParseIP("10.20.30.40"), ipNet, 1024)
	if err != nil {
		t.Fatalf("localNetworkFromIPNet returned error: %v", err)
	}

	if result.StartIP != "10.20.30.1" {
		t.Fatalf("StartIP = %q, want 10.20.30.1", result.StartIP)
	}
	if result.EndIP != "10.20.30.254" {
		t.Fatalf("EndIP = %q, want 10.20.30.254", result.EndIP)
	}
	if result.HostCount != 254 {
		t.Fatalf("HostCount = %d, want 254", result.HostCount)
	}
	if !result.Limited {
		t.Fatal("Limited = false, want true")
	}
}

func assertDevice(
	t *testing.T,
	device model.NetworkScanDevice,
	wantIP string,
	wantStatus string,
	wantHostname string,
	wantMACAddress string,
	wantOpenPortCount int,
	wantLatency time.Duration,
) {
	t.Helper()

	if device.IP != wantIP {
		t.Fatalf("IP = %q, want %q", device.IP, wantIP)
	}
	if device.Status != wantStatus {
		t.Fatalf("Status = %q, want %q", device.Status, wantStatus)
	}
	if device.Hostname != wantHostname {
		t.Fatalf("Hostname = %q, want %q", device.Hostname, wantHostname)
	}
	if device.MACAddress != wantMACAddress {
		t.Fatalf("MACAddress = %q, want %q", device.MACAddress, wantMACAddress)
	}
	if len(device.OpenPorts) != wantOpenPortCount {
		t.Fatalf("len(OpenPorts) = %d, want %d", len(device.OpenPorts), wantOpenPortCount)
	}
	if device.Latency != wantLatency {
		t.Fatalf("Latency = %s, want %s", device.Latency, wantLatency)
	}
}
