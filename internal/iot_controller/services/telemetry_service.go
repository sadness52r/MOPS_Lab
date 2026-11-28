package services

import (
	"fmt"
	models "mops/internal/iot_controller/models"
	repositories "mops/internal/iot_controller/repositories"
)

type TelemetryService struct {
	repository *repositories.TelemetryRepository
}

func NewTelemetryService(repository *repositories.TelemetryRepository) *TelemetryService {
	return &TelemetryService{repository}
}

func (s *TelemetryService) ProcessMessage(message models.TelemetryMessage) (error, error) {
	qErr := s.repository.PutMessageIntoQueue(message)
	if qErr != nil {
		qErr = fmt.Errorf("put message into queue: %w", qErr)
	}

	dbErr := s.repository.AddMessageIntoDatabase(message)
	if dbErr != nil {
		dbErr = fmt.Errorf("add message into database: %w", dbErr)
	}

	return qErr, dbErr
}
