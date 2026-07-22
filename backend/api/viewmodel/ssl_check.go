package viewmodel

import (
	"errors"
	"strings"
	"time"

	"github.com/mirza-simsek/net-scope/backend/common/model"
)

type SSLCheckRequest struct {
	Target    string `json:"target"`
	Port      int    `json:"port"`
	TimeoutMs int    `json:"timeoutMs"`
}

func (r SSLCheckRequest) Validate() error {
	if strings.TrimSpace(r.Target) == "" {
		return errors.New("hedef zorunludur")
	}
	if r.Port != 0 && (r.Port < 1 || r.Port > 65535) {
		return errors.New("port 1 ile 65535 arasında olmalıdır")
	}
	return nil
}

func (r SSLCheckRequest) ToServiceInput() model.SSLCheckInput {
	return model.SSLCheckInput{
		Target:    r.Target,
		Port:      r.Port,
		TimeoutMs: r.TimeoutMs,
	}
}

type SSLChainCertificateResponse struct {
	Label   string `json:"label"`
	Subject string `json:"subject"`
	Found   bool   `json:"found"`
}

type SSLCheckResponse struct {
	Success            bool                          `json:"success"`
	Target             string                        `json:"target"`
	Port               int                           `json:"port"`
	Status             string                        `json:"status"`
	Message            string                        `json:"message"`
	Issuer             string                        `json:"issuer"`
	NotBefore          string                        `json:"notBefore"`
	NotAfter           string                        `json:"notAfter"`
	DaysUntilExpiry    int                           `json:"daysUntilExpiry"`
	DurationMs         int64                         `json:"durationMs"`
	CheckedAt          string                        `json:"checkedAt"`
	SerialNumber       string                        `json:"serialNumber"`
	SignatureAlgorithm string                        `json:"signatureAlgorithm"`
	FingerprintSHA1    string                        `json:"fingerprintSha1"`
	FingerprintMD5     string                        `json:"fingerprintMd5"`
	Chain              []SSLChainCertificateResponse `json:"chain"`
}

func NewSSLCheckResponse(result model.SSLCheckResult) SSLCheckResponse {
	chain := make([]SSLChainCertificateResponse, len(result.Chain))
	for i, cert := range result.Chain {
		chain[i] = SSLChainCertificateResponse{
			Label:   cert.Label,
			Subject: cert.Subject,
			Found:   cert.Found,
		}
	}

	return SSLCheckResponse{
		Success:            true,
		Target:             result.Target,
		Port:               result.Port,
		Status:             result.Status,
		Message:            result.Message,
		Issuer:             result.Issuer,
		NotBefore:          result.NotBefore.UTC().Format(time.RFC3339),
		NotAfter:           result.NotAfter.UTC().Format(time.RFC3339),
		DaysUntilExpiry:    result.DaysUntilExpiry,
		DurationMs:         result.Duration.Milliseconds(),
		CheckedAt:          result.CheckedAt.UTC().Format(time.RFC3339),
		SerialNumber:       result.SerialNumber,
		SignatureAlgorithm: result.SignatureAlgorithm,
		FingerprintSHA1:    result.FingerprintSHA1,
		FingerprintMD5:     result.FingerprintMD5,
		Chain:              chain,
	}
}
