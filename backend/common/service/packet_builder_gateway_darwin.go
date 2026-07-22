//go:build darwin

package service

import (
	"bufio"
	"errors"
	"net"
	"os/exec"
	"strings"
)

// getDefaultGateway "route -n get default" komutunun çıktısını ayrıştırarak
// sistemin varsayılan gateway IP adresini döner.
func getDefaultGateway(_ string) (net.IP, error) {
	output, err := exec.Command("route", "-n", "get", "default").CombinedOutput()
	if err != nil {
		return nil, err
	}

	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "gateway:") {
			continue
		}

		gateway := strings.TrimSpace(strings.TrimPrefix(line, "gateway:"))
		ip := net.ParseIP(gateway).To4()
		if ip == nil {
			return nil, errors.New("gateway IP adresi ayrıştırılamadı")
		}

		return ip, nil
	}

	return nil, errors.New("varsayılan gateway bulunamadı")
}
