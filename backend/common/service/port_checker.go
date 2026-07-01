package service

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	PortStatusOpen    = "open"
	PortStatusClosed  = "closed"
	PortStatusTimeout = "timeout"
)

type PortCheckInput struct {
	Target    string
	Port      int
	TimeoutMs int
}

type PortCheckResult struct {
	Target    string
	Port      int
	Status    string
	Message   string
	Duration  time.Duration
	CheckedAt time.Time
}

type IPortCheckService interface {
	Check(ctx context.Context, input PortCheckInput) (PortCheckResult, error)
}

type PortCheckService struct {
	defaultTimeout time.Duration
}

func NewPortCheckService(defaultTimeout time.Duration) PortCheckService {
	return PortCheckService{defaultTimeout: defaultTimeout}
}

func (s PortCheckService) Check(ctx context.Context, input PortCheckInput) (PortCheckResult, error) {
	target, err := normalizeTarget(input.Target)
	if err != nil {
		return PortCheckResult{}, err
	}
	if input.Port < 1 || input.Port > 65535 {
		return PortCheckResult{}, errors.New("port must be between 1 and 65535")
	}

	timeout := s.defaultTimeout
	if input.TimeoutMs > 0 {
		timeout = time.Duration(input.TimeoutMs) * time.Millisecond
	}
	if timeout < 500*time.Millisecond {
		timeout = 500 * time.Millisecond
	}
	if timeout > 5*time.Second {
		timeout = 5 * time.Second
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	start := time.Now()
	address := net.JoinHostPort(target, strconv.Itoa(input.Port))
	dialer := net.Dialer{Timeout: timeout}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	duration := time.Since(start)

	result := PortCheckResult{
		Target:    target,
		Port:      input.Port,
		Duration:  duration,
		CheckedAt: time.Now(),
	}

	if err == nil {
		_ = conn.Close()
		result.Status = PortStatusOpen
		result.Message = fmt.Sprintf("%s:%d is reachable", target, input.Port)
		return result, nil
	}

	if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
		result.Status = PortStatusTimeout
		result.Message = fmt.Sprintf("%s:%d timed out", target, input.Port)
		return result, nil
	}

	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		result.Status = PortStatusTimeout
		result.Message = fmt.Sprintf("%s:%d timed out", target, input.Port)
		return result, nil
	}

	result.Status = PortStatusClosed
	result.Message = fmt.Sprintf("%s:%d is closed or filtered", target, input.Port)
	return result, nil
}

func normalizeTarget(raw string) (string, error) {
	target := strings.TrimSpace(raw)
	if target == "" {
		return "", errors.New("target is required")
	}

	if strings.Contains(target, "://") {
		parsed, err := url.Parse(target)
		if err != nil || parsed.Hostname() == "" {
			return "", errors.New("target must be an IP address or domain")
		}
		target = parsed.Hostname()
	}

	if strings.ContainsAny(target, "/?#") {
		return "", errors.New("target must not include a path or query")
	}

	if host, _, err := net.SplitHostPort(target); err == nil {
		target = host
	}

	return strings.Trim(target, "[]"), nil
}
