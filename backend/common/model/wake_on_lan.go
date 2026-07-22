package model

import "time"

type WakeOnLANInput struct {
	MACAddress  string
	BroadcastIP string
	Port        int
}

type WakeOnLANResult struct {
	MACAddress  string
	BroadcastIP string
	Port        int
	SentAt      time.Time
}
