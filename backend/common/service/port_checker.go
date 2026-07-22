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

	"github.com/mirza-simsek/net-scope/backend/common/model"
)

type IPortCheckService interface {
	Check(ctx context.Context, input model.PortCheckInput) (model.PortCheckResult, error)
}

type PortCheckService struct {
	defaultTimeout time.Duration
}

func NewPortCheckService(defaultTimeout time.Duration) PortCheckService {
	return PortCheckService{defaultTimeout: defaultTimeout}
}

func (s PortCheckService) Check(ctx context.Context, input model.PortCheckInput) (model.PortCheckResult, error) {
	target, err := normalizeTarget(input.Target)
	if err != nil {
		return model.PortCheckResult{}, err
	}
	if input.Port < 1 || input.Port > 65535 {
		return model.PortCheckResult{}, errors.New("port 1 ile 65535 arasında olmalıdır")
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

	result := model.PortCheckResult{
		Target:    target,
		Port:      input.Port,
		Duration:  duration,
		CheckedAt: time.Now(),
	}

	if err == nil {
		_ = conn.Close()
		result.Status = model.PortStatusOpen
		result.Message = fmt.Sprintf("%s:%d erişilebilir", target, input.Port)
		return result, nil
	}

	if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
		result.Status = model.PortStatusTimeout
		result.Message = fmt.Sprintf("%s:%d zaman aşımına uğradı", target, input.Port)
		return result, nil
	}

	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		result.Status = model.PortStatusTimeout
		result.Message = fmt.Sprintf("%s:%d zaman aşımına uğradı", target, input.Port)
		return result, nil
	}

	result.Status = model.PortStatusClosed
	result.Message = fmt.Sprintf("%s:%d kapalı veya filtrelenmiş", target, input.Port)
	return result, nil
}

func normalizeTarget(raw string) (string, error) {
	target := strings.TrimSpace(raw)
	if target == "" {
		return "", errors.New("hedef zorunludur")
	}

	if strings.Contains(target, "://") {
		parsed, err := url.Parse(target)
		if err != nil || parsed.Hostname() == "" {
			return "", errors.New("hedef IP adresi veya domain olmalıdır")
		}
		target = parsed.Hostname()
	}

	if strings.ContainsAny(target, "/?#") {
		return "", errors.New("hedef path veya query içermemelidir")
	}

	if host, _, err := net.SplitHostPort(target); err == nil {
		target = host
	}

	return strings.Trim(target, "[]"), nil
}
