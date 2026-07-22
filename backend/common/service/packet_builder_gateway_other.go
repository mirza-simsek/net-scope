//go:build !linux && !darwin

package service

import (
	"errors"
	"net"
)

// getDefaultGateway bu platformda henüz desteklenmiyor (Linux ve macOS dışı).
func getDefaultGateway(_ string) (net.IP, error) {
	return nil, errors.New("bu platformda varsayılan gateway bulma desteklenmiyor")
}
