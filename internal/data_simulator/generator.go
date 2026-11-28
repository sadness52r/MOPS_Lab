package datasimulator

import (
	"log"
	"math/rand/v2"
	models "mops/internal/iot_controller/models"
	"sync"
	"time"
)

func generate(iot_id uint64, delay time.Duration) {
	client := NewTelemetryClient(
		"http://localhost:8080/api/v1/telemetry", // move into yml or env
	)

	for {
		message := models.TelemetryMessage{
			ThingID:   int(iot_id),
			Value:     rand.IntN(100),
			Timestamp: time.Now().UTC(),
		}

		if err := client.SendMessage(message); err != nil {
			log.Printf("failed to send telemetry: %v", err)
		}

		time.Sleep(delay)
	}
}

func Process(cfg Config) {
	var wg sync.WaitGroup
	for iot_id := range cfg.IoTCount {
		wg.Go(func() {
			generate(iot_id, cfg.Delay)
		},
		)
	}
	wg.Wait()
}
