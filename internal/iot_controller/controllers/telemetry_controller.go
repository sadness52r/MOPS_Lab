package controllers

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	services "mops/internal/iot_controller/services"
	models "mops/internal/models"
	"net/http"
	"time"
)

type TelemetryController struct {
	service *services.TelemetryService
}

func NewTelemetryController(service *services.TelemetryService) *TelemetryController {
	return &TelemetryController{service}
}

func (c *TelemetryController) ReceiveTelemetry(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var message models.TelemetryMessage
	if err := decoder.Decode(&message); err != nil {
		http.Error(w, "request body must contain a valid telemetry JSON object", http.StatusBadRequest)
		return
	}

	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		http.Error(w, "request body must contain exactly one JSON object", http.StatusBadRequest)
		return
	}
	if message.Timestamp.IsZero() {
		http.Error(w, "timestamp is required", http.StatusBadRequest)
		return
	}
	if message.Timestamp.After(time.Now()) {
		http.Error(w, "timestamp cannot be in the future", http.StatusBadRequest)
		return
	}

	qErr, dbErr := c.service.ProcessMessage(message)
	if qErr != nil || dbErr != nil {
		if qErr != nil {
			slog.Error("failed to publish telemetry", "thing_id", message.ThingID, "error", qErr)
		}

		if dbErr != nil {
			slog.Error("failed to store telemetry", "thing_id", message.ThingID, "error", dbErr)
		}

		http.Error(w, "failed to process telemetry message", http.StatusInternalServerError)
		return
	}

	slog.Debug("telemetry accepted", "thing_id", message.ThingID)
	w.WriteHeader(http.StatusAccepted)
}
