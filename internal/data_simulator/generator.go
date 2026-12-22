package datasimulator

import (
	"log/slog"
	"math/rand/v2"
	models "mops/internal/models"
	"sync"
	"time"
)

func generate(controllerURL string, iot_id uint64, delay time.Duration, op_timeout time.Duration) {
	client := NewTelemetryClient(
		controllerURL,
		op_timeout,
	)

	for {
		message := models.TelemetryMessage{
			ThingID:   int(iot_id),
			Value:     rand.IntN(100),
			Timestamp: time.Now().UTC(),
		}

		if err := client.SendMessage(message); err != nil {
			slog.Error("failed to send telemetry", "thing_id", message.ThingID, "error", err)
		} else {
			slog.Debug("telemetry sent", "thing_id", message.ThingID)
		}

		time.Sleep(delay)
	}
}

func Process(controllerURL string, cfg models.Config) {
	var wg sync.WaitGroup
	for iot_id := range cfg.IoTCount {
		wg.Go(func() {
			generate(controllerURL, iot_id, cfg.Delay, cfg.OpTimeout)
		},
		)
	}
	wg.Wait()
}
