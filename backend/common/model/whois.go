package model

import "time"

type WhoisInput struct {
	Domain string
}

type WhoisResult struct {
	Domain      string
	WhoisServer string
	Registrar   string
	CreatedAt   string
	UpdatedAt   string
	ExpiresAt   string
	NameServers []string
	Status      []string
	Raw         string
	Duration    time.Duration
	CheckedAt   time.Time
}
