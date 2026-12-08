package models

import "time"

type TelemetryMessage struct {
	ThingID   int       `json:"thing_id" bson:"thing_id"`
	Value     int       `json:"value" bson:"value"`
	Timestamp time.Time `json:"timestamp" bson:"timestamp"`
}
