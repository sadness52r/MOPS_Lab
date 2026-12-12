package routers

import (
	controllers "mops/internal/iot_controller/controllers"
	"net/http"
)

func NewTelemetryRouter(controller *controllers.TelemetryController, telemetryEndpoint string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST "+telemetryEndpoint, controller.ReceiveTelemetry)
	return mux
}
