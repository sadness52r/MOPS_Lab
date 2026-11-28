package routers

import (
	controllers "mops/internal/iot_controller/controllers"
	"net/http"
)

const TELEMETRY_ENDPOINT = "/api/v1/telemetry"

func NewTelemetryRouter(controller *controllers.TelemetryController) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST "+TELEMETRY_ENDPOINT, controller.ReceiveTelemetry)
	return mux
}
