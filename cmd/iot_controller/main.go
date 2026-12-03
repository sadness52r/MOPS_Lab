package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	env "mops/internal/env"
	controllers "mops/internal/iot_controller/controllers"
	repositories "mops/internal/iot_controller/repositories"
	routers "mops/internal/iot_controller/routers"
	services "mops/internal/iot_controller/services"
	models "mops/internal/models"
)

func main() {
	pathToCfg, err := env.GetEnv("PATH_TO_CFG")
	if err != nil {
		return
	}
	telemetryEndpoint, err := env.GetEnv("TELEMETRY_ENDPOINT")
	if err != nil {
		return
	}
	address, err := env.GetEnv("IOT_CONTROLLER_ADDRESS")
	if err != nil {
		return
	}
	mongoURI, err := env.GetEnv("MONGO_URI")
	if err != nil {
		return
	}
	rabbitURI, err := env.GetEnv("RABBIT_URI")
	if err != nil {
		return
	}

	cfg, err := models.NewConfig(pathToCfg)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	telemetryRepository, err := repositories.NewTelemetryRepository(
		mongoURI,
		rabbitURI,
		cfg,
	)
	if err != nil {
		log.Fatalf("failed to init repository: %v", err)
	}
	defer telemetryRepository.Close()

	telemetryService := services.NewTelemetryService(telemetryRepository)
	telemetryController := controllers.NewTelemetryController(telemetryService)
	telemetryRouter := routers.NewTelemetryRouter(telemetryController, telemetryEndpoint)

	server := &http.Server{
		Addr:    address,
		Handler: telemetryRouter,
	}

	// server interruption handling
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("iot_controller listening on %s", address)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("iot_controller server failed: %v", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.OpTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
