package main

import (
	"context"
	"errors"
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
	var errs []error

	getEnvWithError := func(name string) string {
		value, err := env.GetEnv(name)
		if err != nil {
			errs = append(errs, err)
		}
		return value
	}

	pathToCfg := getEnvWithError("PATH_TO_CFG")
	telemetryEndpoint := getEnvWithError("TELEMETRY_ENDPOINT")
	address := getEnvWithError("IOT_CONTROLLER_ADDRESS")
	mongoURI := getEnvWithError("MONGO_URI")
	rabbitURI := getEnvWithError("RABBIT_URI")

	if err := errors.Join(errs...); err != nil {
		log.Fatalf("failed to load variables from env: %v", err)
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
