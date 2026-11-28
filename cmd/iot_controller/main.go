package main

import (
	"log"
	"net/http"

	controllers "mops/internal/iot_controller/controllers"
	repositories "mops/internal/iot_controller/repositories"
	routers "mops/internal/iot_controller/routers"
	services "mops/internal/iot_controller/services"
)

const ADDRESS = ":8080"

func main() {
	telemetryRepository := repositories.NewTelemetryRepository()
	telemetryService := services.NewTelemetryService(telemetryRepository)
	telemetryController := controllers.NewTelemetryController(telemetryService)
	telemetryRouter := routers.NewTelemetryRouter(telemetryController)

	server := &http.Server{
		Addr:    ADDRESS,
		Handler: telemetryRouter,
	}

	log.Printf("iot_controller listening on %s", ADDRESS)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("iot_controller server failed: %v", err)
	}
}
