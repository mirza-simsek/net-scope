package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Server ServerConfig
}

type ServerConfig struct {
	Host                    string
	Port                    string
	ReadTimeout             time.Duration
	WriteTimeout            time.Duration
	PortCheckTimeout        time.Duration
	NetworkScanTimeout      time.Duration
	NetworkScanMaxHost      int
	NetworkScanWorkers      int
	SSLCheckTimeout         time.Duration
	DNSCheckTimeout         time.Duration
	WhoisTimeout            time.Duration
	MyIPLookupTimeout       time.Duration
	PacketCaptureMaxPackets int
	SMTPFromAddress         string
}

func Load() Config {
	return Config{
		Server: ServerConfig{
			Host:                    getEnv("NETSCOPE_HOST", "0.0.0.0"),
			Port:                    getEnv("NETSCOPE_PORT", "8081"),
			ReadTimeout:             time.Duration(getEnvInt("NETSCOPE_READ_TIMEOUT_SECONDS", 10)) * time.Second,
			WriteTimeout:            time.Duration(getEnvInt("NETSCOPE_WRITE_TIMEOUT_SECONDS", 120)) * time.Second,
			PortCheckTimeout:        time.Duration(getEnvInt("NETSCOPE_PORT_CHECK_TIMEOUT_MS", 3000)) * time.Millisecond,
			NetworkScanTimeout:      time.Duration(getEnvInt("NETSCOPE_NETWORK_SCAN_TIMEOUT_MS", 1000)) * time.Millisecond,
			NetworkScanMaxHost:      getEnvInt("NETSCOPE_NETWORK_SCAN_MAX_HOSTS", 1024),
			NetworkScanWorkers:      getEnvInt("NETSCOPE_NETWORK_SCAN_WORKERS", 50),
			SSLCheckTimeout:         time.Duration(getEnvInt("NETSCOPE_SSL_CHECK_TIMEOUT_MS", 5000)) * time.Millisecond,
			DNSCheckTimeout:         time.Duration(getEnvInt("NETSCOPE_DNS_CHECK_TIMEOUT_MS", 3000)) * time.Millisecond,
			WhoisTimeout:            time.Duration(getEnvInt("NETSCOPE_WHOIS_TIMEOUT_MS", 5000)) * time.Millisecond,
			MyIPLookupTimeout:       time.Duration(getEnvInt("NETSCOPE_MY_IP_LOOKUP_TIMEOUT_MS", 4000)) * time.Millisecond,
			PacketCaptureMaxPackets: getEnvInt("NETSCOPE_PACKET_CAPTURE_MAX_PACKETS", 500),
			SMTPFromAddress:         getEnv("SMTP_FROM", "mirza@macbookpro.local"),
		},
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getEnvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}
