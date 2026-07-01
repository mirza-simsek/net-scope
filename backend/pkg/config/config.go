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
	Host             string
	Port             string
	ReadTimeout      time.Duration
	WriteTimeout     time.Duration
	PortCheckTimeout time.Duration
}

func Load() Config {
	return Config{
		Server: ServerConfig{
			Host:             getEnv("NETSCOPE_HOST", "0.0.0.0"),
			Port:             getEnv("NETSCOPE_PORT", "8080"),
			ReadTimeout:      10 * time.Second,
			WriteTimeout:     10 * time.Second,
			PortCheckTimeout: time.Duration(getEnvInt("NETSCOPE_PORT_CHECK_TIMEOUT_MS", 3000)) * time.Millisecond,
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
