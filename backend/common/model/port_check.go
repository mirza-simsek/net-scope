package model

import "time"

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
