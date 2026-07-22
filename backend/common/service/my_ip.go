package service

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/mirza-simsek/net-scope/backend/common/model"
)

// c.IP() sadece bağlantının geldiği TCP eşini (localde her zaman 127.0.0.1) verir;
// gerçek herkese açık IP'yi bulmak için dışarıya, IP'mizi bize yansıtan servislere
// istek atıp yanıtı okumamız gerekiyor (whatismyipaddress.com'un yaptığının aynısı).
var myIPProviders = []string{
	"https://api.ipify.org",
	"https://ifconfig.me/ip",
	"https://checkip.amazonaws.com",
}

type IMyIPService interface {
	Lookup(ctx context.Context) (model.MyIPResult, error)
}

type MyIPService struct {
	timeout time.Duration
}

func NewMyIPService(timeout time.Duration) MyIPService {
	return MyIPService{timeout: timeout}
}

func (s MyIPService) Lookup(ctx context.Context) (model.MyIPResult, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	ip, err := fetchPublicIP(ctx)
	if err != nil {
		return model.MyIPResult{}, errors.New("herkese açık IP adresi tespit edilemedi")
	}

	result := model.MyIPResult{IP: ip}

	// Reverse DNS başarısız olabilir (PTR kaydı yoksa); bu durumda hostname'i
	// boş bırakıp IP'yi yine de dönüyoruz, çünkü ana amaç IP'yi göstermek.
	names, err := net.DefaultResolver.LookupAddr(ctx, ip)
	if err == nil && len(names) > 0 {
		result.Hostname = strings.TrimSuffix(names[0], ".")
	}

	return result, nil
}

func fetchPublicIP(ctx context.Context) (string, error) {
	var lastErr error

	for _, provider := range myIPProviders {
		ip, err := fetchIPFrom(ctx, provider)
		if err != nil {
			lastErr = err
			continue
		}

		return ip, nil
	}

	return "", lastErr
}

func fetchIPFrom(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 128))
	if err != nil {
		return "", err
	}

	ip := net.ParseIP(strings.TrimSpace(string(body)))
	if ip == nil {
		return "", errors.New("geçersiz IP yanıtı")
	}

	return ip.String(), nil
}
