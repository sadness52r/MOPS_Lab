package routers

import (
	controllers "mops/internal/iot_controller/controllers"
	"mops/internal/metrics"
	"net/http"
)

func NewTelemetryRouter(controller *controllers.TelemetryController, telemetryEndpoint string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("POST "+telemetryEndpoint, metrics.Instrument(http.HandlerFunc(controller.ReceiveTelemetry)))
	return mux
}
