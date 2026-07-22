package service

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"net"
	"os/exec"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mirza-simsek/net-scope/backend/common/model"
)

const (
	defaultNetworkScanTimeout      = 1 * time.Second
	defaultNetworkScanMaxHost      = 1024
	defaultNetworkScanWorkers      = 50
	defaultNetworkPortProbeTimeout = 450 * time.Millisecond
)

var pingLatencyPattern = regexp.MustCompile(`(?i)time[=<]\s*([0-9]+(?:[.,][0-9]+)?)\s*ms`)
var arpIPPattern = regexp.MustCompile(`(?:\(|\s|^)(\d{1,3}(?:\.\d{1,3}){3})(?:\)|\s|$)`)
var arpMACPattern = regexp.MustCompile(`(?i)([0-9a-f]{2}[:-]){5}[0-9a-f]{2}`)

var defaultPortProbeTargets = []model.PortProbeTarget{
	{Port: 21, Service: "FTP"},
	{Port: 22, Service: "SSH"},
	{Port: 23, Service: "Telnet"},
	{Port: 25, Service: "SMTP"},
	{Port: 53, Service: "DNS"},
	{Port: 80, Service: "HTTP"},
	{Port: 139, Service: "NetBIOS"},
	{Port: 443, Service: "HTTPS"},
	{Port: 445, Service: "SMB"},
	{Port: 3306, Service: "MySQL"},
	{Port: 3389, Service: "RDP"},
	{Port: 5432, Service: "PostgreSQL"},
	{Port: 5900, Service: "VNC"},
	{Port: 8080, Service: "HTTP Alt"},
	{Port: 9100, Service: "Printer"},
}

type INetworkScanService interface {
	Scan(ctx context.Context, input model.NetworkScanInput) (model.NetworkScanResult, error)
	FindLocalNetwork() (model.LocalNetworkResult, error)
}

type NetworkScanService struct {
	defaultTimeout time.Duration
	maxHosts       int
	workers        int
	pinger         NetworkPinger
	resolver       HostResolver
	arpProvider    ARPProvider
	portProber     PortProber
}

func NewNetworkScanService(defaultTimeout time.Duration, maxHosts int, workers int) NetworkScanService {
	return newNetworkScanService(
		defaultTimeout,
		maxHosts,
		workers,
		SystemPinger{},
		DefaultHostResolver{},
		SystemARPProvider{},
		TCPPortProber{},
	)
}

func newNetworkScanService(
	defaultTimeout time.Duration,
	maxHosts int,
	workers int,
	pinger NetworkPinger,
	resolver HostResolver,
	arpProvider ARPProvider,
	portProber PortProber,
) NetworkScanService {
	if defaultTimeout <= 0 {
		defaultTimeout = defaultNetworkScanTimeout
	}
	if maxHosts <= 0 {
		maxHosts = defaultNetworkScanMaxHost
	}
	if workers <= 0 {
		workers = defaultNetworkScanWorkers
	}

	return NetworkScanService{
		defaultTimeout: clampDuration(defaultTimeout, 250*time.Millisecond, 5*time.Second),
		maxHosts:       maxHosts,
		workers:        clampInt(workers, 1, 256),
		pinger:         pinger,
		resolver:       resolver,
		arpProvider:    arpProvider,
		portProber:     portProber,
	}
}

type NetworkPinger interface {
	Ping(ctx context.Context, target string, timeout time.Duration) model.PingProbeResult
}

type HostResolver interface {
	LookupAddr(ctx context.Context, address string) ([]string, error)
}

type ARPProvider interface {
	Read(ctx context.Context) (map[string]string, error)
}

type PortProber interface {
	Probe(ctx context.Context, target string, ports []model.PortProbeTarget, timeout time.Duration) []model.NetworkOpenPort
}

type SystemPinger struct{}

type DefaultHostResolver struct{}

type SystemARPProvider struct{}

type TCPPortProber struct{}

func (s NetworkScanService) Scan(ctx context.Context, input model.NetworkScanInput) (model.NetworkScanResult, error) {
	ipNumbers, err := parseIPQuery(input.Range, s.maxHosts)
	if err != nil {
		return model.NetworkScanResult{}, err
	}

	hostCount := len(ipNumbers)

	timeout := s.defaultTimeout
	if input.TimeoutMs > 0 {
		timeout = time.Duration(input.TimeoutMs) * time.Millisecond
	}
	timeout = clampDuration(timeout, 250*time.Millisecond, 5*time.Second)

	startedAt := time.Now()
	results := make([]model.NetworkScanDevice, hostCount)
	jobs := make(chan networkScanJob)

	workerCount := minInt(s.workers, hostCount)
	var wg sync.WaitGroup
	wg.Add(workerCount)

	for index := 0; index < workerCount; index++ {
		go func() {
			defer wg.Done()

			for job := range jobs {
				results[job.Index] = s.scanHost(ctx, job.IP, timeout)
			}
		}()
	}

	for index := 0; index < hostCount; index++ {
		select {
		case <-ctx.Done():
			close(jobs)
			wg.Wait()
			return model.NetworkScanResult{}, ctx.Err()
		case jobs <- networkScanJob{
			Index: index,
			IP:    uint32ToIPv4(ipNumbers[index]).String(),
		}:
		}
	}

	close(jobs)
	wg.Wait()

	s.enrichActiveDevices(ctx, results)

	activeCount := 0
	for _, device := range results {
		if device.Status == model.NetworkDeviceStatusActive {
			activeCount++
		}
	}

	return model.NetworkScanResult{
		Devices:      results,
		ScannedCount: hostCount,
		ActiveCount:  activeCount,
		Duration:     time.Since(startedAt),
		ScannedAt:    time.Now(),
	}, nil
}

func (s NetworkScanService) enrichActiveDevices(ctx context.Context, devices []model.NetworkScanDevice) {
	s.applyMACAddresses(ctx, devices)
	s.applyOpenPorts(ctx, devices)
}

func (s NetworkScanService) applyMACAddresses(ctx context.Context, devices []model.NetworkScanDevice) {
	if s.arpProvider == nil {
		return
	}

	arpCtx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()

	macByIP, err := s.arpProvider.Read(arpCtx)
	if err != nil {
		return
	}

	for index := range devices {
		if devices[index].Status != model.NetworkDeviceStatusActive {
			continue
		}

		devices[index].MACAddress = macByIP[devices[index].IP]
		if devices[index].MACAddress != "" {
			devices[index].Vendor = lookupMACVendor(devices[index].MACAddress)
		}
	}
}

func (s NetworkScanService) applyOpenPorts(ctx context.Context, devices []model.NetworkScanDevice) {
	if s.portProber == nil {
		return
	}

	activeIndexes := make([]int, 0)
	for index := range devices {
		if devices[index].Status == model.NetworkDeviceStatusActive {
			activeIndexes = append(activeIndexes, index)
		}
	}
	if len(activeIndexes) == 0 {
		return
	}

	jobs := make(chan int)
	workerCount := minInt(s.workers, len(activeIndexes))

	var wg sync.WaitGroup
	wg.Add(workerCount)

	for worker := 0; worker < workerCount; worker++ {
		go func() {
			defer wg.Done()

			for index := range jobs {
				ports := s.portProber.Probe(
					ctx,
					devices[index].IP,
					defaultPortProbeTargets,
					defaultNetworkPortProbeTimeout,
				)
				devices[index].OpenPorts = ports
			}
		}()
	}

	for _, index := range activeIndexes {
		select {
		case <-ctx.Done():
			close(jobs)
			wg.Wait()
			return
		case jobs <- index:
		}
	}

	close(jobs)
	wg.Wait()
}

func (s NetworkScanService) FindLocalNetwork() (model.LocalNetworkResult, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return model.LocalNetworkResult{}, err
	}

	var fallback *model.LocalNetworkResult
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			ip, ipNet, ok := interfaceIPv4Network(addr)
			if !ok {
				continue
			}

			result, err := localNetworkFromIPNet(iface.Name, ip, ipNet, s.maxHosts)
			if err != nil {
				continue
			}

			if isPrivateIPv4(ip) {
				return result, nil
			}

			if fallback == nil {
				fallback = &result
			}
		}
	}

	if fallback != nil {
		return *fallback, nil
	}

	return model.LocalNetworkResult{}, errors.New("aktif IPv4 ağ arayüzü bulunamadı")
}

func (s NetworkScanService) scanHost(ctx context.Context, ip string, timeout time.Duration) model.NetworkScanDevice {
	checkedAt := time.Now()
	pingResult := s.pinger.Ping(ctx, ip, timeout)

	device := model.NetworkScanDevice{
		IP:        ip,
		Status:    pingResult.Status,
		Message:   pingResult.Message,
		Latency:   pingResult.Latency,
		CheckedAt: checkedAt,
	}

	if pingResult.Status == model.NetworkDeviceStatusActive {
		device.Hostname = s.lookupHostname(ctx, ip)
	}

	return device
}

func (s NetworkScanService) lookupHostname(ctx context.Context, ip string) string {
	if s.resolver == nil {
		return ""
	}

	lookupCtx, cancel := context.WithTimeout(ctx, 750*time.Millisecond)
	defer cancel()

	names, err := s.resolver.LookupAddr(lookupCtx, ip)
	if err != nil || len(names) == 0 {
		return ""
	}

	return strings.TrimSuffix(names[0], ".")
}

func (SystemPinger) Ping(ctx context.Context, target string, timeout time.Duration) model.PingProbeResult {
	commandCtx, cancel := context.WithTimeout(ctx, timeout+500*time.Millisecond)
	defer cancel()

	args := pingArgs(target, timeout)
	start := time.Now()
	output, err := exec.CommandContext(commandCtx, "ping", args...).CombinedOutput()
	elapsed := time.Since(start)

	if errors.Is(commandCtx.Err(), context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return model.PingProbeResult{
			Status:  model.NetworkDeviceStatusNoResponse,
			Message: "Ping zaman aşımına uğradı",
		}
	}

	if errors.Is(err, exec.ErrNotFound) {
		return model.PingProbeResult{
			Status:  model.NetworkDeviceStatusError,
			Message: "Ping komutu bulunamadı",
		}
	}

	if err != nil {
		return model.PingProbeResult{
			Status:  model.NetworkDeviceStatusNoResponse,
			Message: "Ping yanıtı yok",
		}
	}

	latency := parsePingLatency(string(output))
	if latency <= 0 {
		latency = elapsed
	}

	return model.PingProbeResult{
		Status:  model.NetworkDeviceStatusActive,
		Message: "Ping yanıtı alındı",
		Latency: latency,
	}
}

func (DefaultHostResolver) LookupAddr(ctx context.Context, address string) ([]string, error) {
	return net.DefaultResolver.LookupAddr(ctx, address)
}

func (SystemARPProvider) Read(ctx context.Context) (map[string]string, error) {
	output, err := exec.CommandContext(ctx, "arp", "-an").CombinedOutput()
	if err != nil {
		return nil, err
	}

	return parseARPTable(string(output)), nil
}

func (TCPPortProber) Probe(ctx context.Context, target string, ports []model.PortProbeTarget, timeout time.Duration) []model.NetworkOpenPort {
	if timeout <= 0 {
		timeout = defaultNetworkPortProbeTimeout
	}

	results := make(chan model.NetworkOpenPort, len(ports))
	var wg sync.WaitGroup
	wg.Add(len(ports))

	for _, port := range ports {
		go func(port model.PortProbeTarget) {
			defer wg.Done()

			probeCtx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()

			address := net.JoinHostPort(target, strconv.Itoa(port.Port))
			dialer := net.Dialer{Timeout: timeout}
			conn, err := dialer.DialContext(probeCtx, "tcp", address)
			if err != nil {
				return
			}

			_ = conn.Close()
			results <- model.NetworkOpenPort{
				Port:    port.Port,
				Service: port.Service,
			}
		}(port)
	}

	wg.Wait()
	close(results)

	openPorts := make([]model.NetworkOpenPort, 0)
	for result := range results {
		openPorts = append(openPorts, result)
	}

	sort.Slice(openPorts, func(i int, j int) bool {
		return openPorts[i].Port < openPorts[j].Port
	})

	return openPorts
}

type networkScanJob struct {
	Index int
	IP    string
}

func interfaceIPv4Network(addr net.Addr) (net.IP, *net.IPNet, bool) {
	ipNet, ok := addr.(*net.IPNet)
	if !ok {
		return nil, nil, false
	}

	ip := ipNet.IP.To4()
	if ip == nil || ip.IsLoopback() || ip.IsUnspecified() || ip.IsMulticast() || ip.IsLinkLocalUnicast() {
		return nil, nil, false
	}

	return ip, ipNet, true
}

func localNetworkFromIPNet(interfaceName string, ip net.IP, ipNet *net.IPNet, maxHosts int) (model.LocalNetworkResult, error) {
	ipv4 := ip.To4()
	if ipv4 == nil {
		return model.LocalNetworkResult{}, errors.New("yerel ağ IP adresi IPv4 olmalıdır")
	}

	prefix, bits := ipNet.Mask.Size()
	if bits != 32 || prefix < 0 {
		return model.LocalNetworkResult{}, errors.New("yerel ağ maskesi IPv4 olmalıdır")
	}

	if maxHosts <= 0 {
		maxHosts = defaultNetworkScanMaxHost
	}

	ipNumber := ipv4ToUint32(ipv4)
	maskNumber := ipv4ToUint32(net.IP(ipNet.Mask))
	networkNumber := ipNumber & maskNumber
	totalAddresses := uint64(1) << uint(32-prefix)
	broadcastNumber := networkNumber + uint32(totalAddresses-1)

	startNumber := networkNumber
	endNumber := broadcastNumber
	if prefix < 31 {
		startNumber = networkNumber + 1
		endNumber = broadcastNumber - 1
	}

	hostCount := uint64(endNumber-startNumber) + 1
	limited := false
	if hostCount > uint64(maxHosts) {
		limited = true
		startNumber, endNumber = limitedLocalScanRange(ipNumber, startNumber, endNumber, maxHosts)
		hostCount = uint64(endNumber-startNumber) + 1
	}

	return model.LocalNetworkResult{
		InterfaceName: interfaceName,
		IP:            ipv4.String(),
		CIDR:          prefix,
		Network:       uint32ToIPv4(networkNumber).String(),
		Broadcast:     uint32ToIPv4(broadcastNumber).String(),
		StartIP:       uint32ToIPv4(startNumber).String(),
		EndIP:         uint32ToIPv4(endNumber).String(),
		HostCount:     int(hostCount),
		Limited:       limited,
	}, nil
}

func limitedLocalScanRange(ipNumber uint32, networkStart uint32, networkEnd uint32, maxHosts int) (uint32, uint32) {
	if maxHosts <= 0 {
		maxHosts = defaultNetworkScanMaxHost
	}

	preferredMask := uint32(0xFFFFFF00)
	preferredStart := (ipNumber & preferredMask) + 1
	preferredEnd := (ipNumber & preferredMask) + 254

	if preferredStart >= networkStart && preferredEnd <= networkEnd && preferredEnd >= preferredStart {
		return preferredStart, preferredEnd
	}

	window := uint32(maxHosts)
	if window == 0 {
		window = defaultNetworkScanMaxHost
	}

	half := window / 2
	start := ipNumber
	if ipNumber > networkStart+half {
		start = ipNumber - half
	} else {
		start = networkStart
	}

	end := start + window - 1
	if end > networkEnd || end < start {
		end = networkEnd
		if end >= window-1 && end-window+1 >= networkStart {
			start = end - window + 1
		}
	}

	return start, end
}

func parseARPTable(output string) map[string]string {
	macByIP := make(map[string]string)
	for _, line := range strings.Split(output, "\n") {
		ipMatch := arpIPPattern.FindStringSubmatch(line)
		macMatch := arpMACPattern.FindString(line)
		if len(ipMatch) != 2 || macMatch == "" {
			continue
		}

		ip := net.ParseIP(ipMatch[1]).To4()
		if ip == nil {
			continue
		}

		mac := normalizeMACAddress(macMatch)
		if mac == "" {
			continue
		}

		macByIP[ip.String()] = mac
	}

	return macByIP
}

func normalizeMACAddress(value string) string {
	normalized := strings.ToUpper(strings.ReplaceAll(value, "-", ":"))
	_, err := net.ParseMAC(normalized)
	if err != nil {
		return ""
	}

	return normalized
}

// parseIPQuery parses a comma-separated list of IP tokens (single IPs,
// "start-end" ranges, or "start-lastOctet" shorthand ranges) into a sorted,
// deduplicated list of IPv4 addresses. It aborts as soon as the unique count
// exceeds maxHosts so a single huge range can't exhaust memory.
func parseIPQuery(query string, maxHosts int) ([]uint32, error) {
	if maxHosts <= 0 {
		maxHosts = defaultNetworkScanMaxHost
	}

	seen := make(map[uint32]struct{})
	found := false

	for _, token := range strings.Split(query, ",") {
		token = strings.TrimSpace(token)
		if token == "" {
			continue
		}

		startNumber, endNumber, err := parseIPToken(token)
		if err != nil {
			return nil, err
		}

		found = true
		for number := startNumber; ; number++ {
			seen[number] = struct{}{}
			if len(seen) > maxHosts {
				return nil, fmt.Errorf("tarama aralığı en fazla %d IP olabilir", maxHosts)
			}
			if number == endNumber {
				break
			}
		}
	}

	if !found {
		return nil, errors.New("en az bir IP adresi veya aralığı girilmelidir")
	}

	numbers := make([]uint32, 0, len(seen))
	for number := range seen {
		numbers = append(numbers, number)
	}
	sort.Slice(numbers, func(i int, j int) bool { return numbers[i] < numbers[j] })

	return numbers, nil
}

// parseIPToken parses a single token into a start/end IPv4 number pair.
// Supported forms: "192.168.1.10" (single host), "192.168.1.1-192.168.1.50"
// (full range) and "192.168.1.1-50" (shorthand, last octet only).
func parseIPToken(token string) (uint32, uint32, error) {
	dashIndex := strings.Index(token, "-")
	if dashIndex == -1 {
		ip, err := parseIPv4(token)
		if err != nil {
			return 0, 0, err
		}

		number := ipv4ToUint32(ip)
		return number, number, nil
	}

	startRaw := strings.TrimSpace(token[:dashIndex])
	endRaw := strings.TrimSpace(token[dashIndex+1:])

	startIP, err := parseIPv4(startRaw)
	if err != nil {
		return 0, 0, err
	}
	startNumber := ipv4ToUint32(startIP)

	var endNumber uint32
	if strings.Contains(endRaw, ".") {
		endIP, err := parseIPv4(endRaw)
		if err != nil {
			return 0, 0, err
		}
		endNumber = ipv4ToUint32(endIP)
	} else {
		lastOctet, err := strconv.Atoi(endRaw)
		if err != nil || lastOctet < 0 || lastOctet > 255 {
			return 0, 0, fmt.Errorf("%q geçerli bir IP aralığı değil", token)
		}
		endNumber = (startNumber &^ 0xFF) | uint32(lastOctet)
	}

	if startNumber > endNumber {
		return 0, 0, fmt.Errorf("%q aralığında başlangıç IP, bitiş IP'den küçük veya eşit olmalıdır", token)
	}

	return startNumber, endNumber, nil
}

func parseIPv4(raw string) (net.IP, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return nil, errors.New("IP adresi zorunludur")
	}

	ip := net.ParseIP(value).To4()
	if ip == nil {
		return nil, fmt.Errorf("%q geçerli bir IPv4 adresi değil", value)
	}

	return ip, nil
}

func ipv4ToUint32(ip net.IP) uint32 {
	return binary.BigEndian.Uint32(ip.To4())
}

func uint32ToIPv4(value uint32) net.IP {
	ip := make(net.IP, net.IPv4len)
	binary.BigEndian.PutUint32(ip, value)
	return ip
}

func isPrivateIPv4(ip net.IP) bool {
	ipv4 := ip.To4()
	if ipv4 == nil {
		return false
	}

	first := ipv4[0]
	second := ipv4[1]

	return first == 10 ||
		(first == 172 && second >= 16 && second <= 31) ||
		(first == 192 && second == 168)
}

func pingArgs(target string, timeout time.Duration) []string {
	timeoutMs := int(math.Ceil(float64(timeout) / float64(time.Millisecond)))

	switch runtime.GOOS {
	case "windows":
		return []string{"-n", "1", "-w", strconv.Itoa(timeoutMs), target}
	case "darwin", "freebsd", "netbsd", "openbsd":
		return []string{"-c", "1", "-W", strconv.Itoa(timeoutMs), target}
	default:
		timeoutSeconds := int(math.Ceil(timeout.Seconds()))
		return []string{"-c", "1", "-W", strconv.Itoa(timeoutSeconds), target}
	}
}

func parsePingLatency(output string) time.Duration {
	matches := pingLatencyPattern.FindStringSubmatch(output)
	if len(matches) != 2 {
		return 0
	}

	value := strings.ReplaceAll(matches[1], ",", ".")
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0
	}

	return time.Duration(parsed * float64(time.Millisecond))
}

func clampDuration(value time.Duration, min time.Duration, max time.Duration) time.Duration {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

func clampInt(value int, min int, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

func minInt(a int, b int) int {
	if a < b {
		return a
	}
	return b
}
