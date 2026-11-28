package repositories

import (
	"log"
	models "mops/internal/iot_controller/models"
)

type TelemetryRepository struct{}

func NewTelemetryRepository() *TelemetryRepository {
	return &TelemetryRepository{}
}

func (r *TelemetryRepository) PutMessageIntoQueue(message models.TelemetryMessage) error {
	log.Printf("new message in queue: %+v\n", message)
	return nil
}

func (r *TelemetryRepository) AddMessageIntoDatabase(message models.TelemetryMessage) error {
	log.Printf("new message in database: %+v\n", message)
	return nil
}
