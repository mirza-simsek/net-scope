//go:build linux

package service

import (
	"bufio"
	"encoding/binary"
	"errors"
	"net"
	"os"
	"strconv"
	"strings"
)

// getDefaultGateway /proc/net/route dosyasını okuyarak verilen arayüzün
// (ya da hiçbiri belirtilmemişse ilk bulunan) varsayılan gateway'ini döner.
func getDefaultGateway(ifaceName string) (net.IP, error) {
	file, err := os.Open("/proc/net/route")
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Scan() // başlık satırını atla

	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 3 {
			continue
		}

		iface, destination, gateway := fields[0], fields[1], fields[2]
		if destination != "00000000" {
			continue
		}
		if ifaceName != "" && iface != ifaceName {
			continue
		}

		gatewayValue, err := strconv.ParseUint(gateway, 16, 32)
		if err != nil {
			continue
		}

		ip := make(net.IP, 4)
		binary.LittleEndian.PutUint32(ip, uint32(gatewayValue))
		return ip, nil
	}

	return nil, errors.New("varsayılan gateway bulunamadı")
}
