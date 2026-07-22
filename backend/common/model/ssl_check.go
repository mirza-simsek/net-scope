package model

import "time"

const (
	SSLStatusValid        = "valid"
	SSLStatusExpiringSoon = "expiring_soon"
	SSLStatusExpired      = "expired"
	SSLStatusInvalid      = "invalid"
)

type SSLCheckInput struct {
	Target    string
	Port      int
	TimeoutMs int
}

type SSLCheckResult struct {
	Target             string
	Port               int
	Status             string
	Message            string
	Issuer             string
	NotBefore          time.Time
	NotAfter           time.Time
	DaysUntilExpiry    int
	Duration           time.Duration
	CheckedAt          time.Time
	SerialNumber       string
	SignatureAlgorithm string
	FingerprintSHA1    string
	FingerprintMD5     string
	Chain              []SSLChainCertificate
}

type SSLChainCertificate struct {
	Label   string
	Subject string
	Found   bool
}
