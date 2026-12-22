package datasimulator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mops/internal/metrics"
	"net/http"
	"time"

	models "mops/internal/models"
)

type TelemetryClient struct {
	url        string
	httpClient *http.Client
}

func NewTelemetryClient(url string, op_timeout time.Duration) *TelemetryClient {
	return &TelemetryClient{
		url: url,
		httpClient: &http.Client{
			Timeout: op_timeout,
		},
	}
}

func (c *TelemetryClient) SendMessage(message models.TelemetryMessage) (err error) {
	defer func() {
		outcome := "success"
		if err != nil {
			outcome = "error"
		}
		metrics.Sent.WithLabelValues(outcome).Inc()
	}()
	jsonData, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("marshal telemetry message: %w", err)
	}

	request, err := http.NewRequest(
		http.MethodPost,
		c.url,
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return fmt.Errorf("create HTTP request: %w", err)
	}

	request.Header.Set("Content-Type", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("send telemetry message: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("iot_controller returned status: %s", response.Status)
	}

	return nil
}
