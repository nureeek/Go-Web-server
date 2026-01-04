package model

import "time"

type KeyValue struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Stats struct {
	Requests      int           `json:"requests"`
	Keys          int           `json:"keys"`
	UptimeSeconds time.Duration `json:"uptime_seconds"`
}

type ServerState struct {
	Requests int
	Keys     int
}
