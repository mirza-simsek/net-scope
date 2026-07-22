package model

import "time"

const (
	DNSServerStatusSuccess  = "success"
	DNSServerStatusNotFound = "not_found"
	DNSServerStatusError    = "error"
)

var DNSRecordTypes = []string{"A", "AAAA", "CNAME", "MX", "NS", "TXT"}

type DNSCheckInput struct {
	Domain     string
	RecordType string
	TimeoutMs  int
}

type DNSServer struct {
	Name     string
	IP       string
	Location string
	Lat      float64
	Lng      float64
}

type DNSServerResult struct {
	Server   DNSServer
	Status   string
	Values   []string
	Message  string
	Duration time.Duration
}

type DNSCheckResult struct {
	Domain     string
	RecordType string
	Servers    []DNSServerResult
	Duration   time.Duration
	CheckedAt  time.Time
}
