package models

import "time"

type TelemetryMessage struct {
	ThingID   int       `json:"thing_id"`
	Value     int       `json:"value"`
	Timestamp time.Time `json:"timestamp"`
}
