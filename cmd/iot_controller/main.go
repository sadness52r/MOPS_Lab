package main

import (
	"context"
	"errors"
	"log/slog"
	"mops/internal/logging"
	"mops/internal/metrics"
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
		logging.Fatal("failed to load variables from env", err)
	}

	cfg, err := models.NewConfig(pathToCfg)
	if err != nil {
		logging.Fatal("failed to load config", err)
	}

	closeLog, err := logging.Init("iot_controller", cfg.Logging)
	if err != nil {
		slog.Error("failed to initialize logging", "error", err)
		os.Exit(1)
	}
	defer closeLog()
	stopMetrics := metrics.Start()
	defer stopMetrics()
	slog.Info("service starting")

	telemetryRepository, err := repositories.NewTelemetryRepository(
		mongoURI,
		rabbitURI,
		cfg,
	)
	if err != nil {
		logging.Fatal("failed to init repository", err)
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
		slog.Info("HTTP server listening", "address", address)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logging.Fatal("iot_controller server failed", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.OpTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown failed", "error", err)
	}
}
