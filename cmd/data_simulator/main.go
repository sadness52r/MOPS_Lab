package main

import (
	"errors"
	"log/slog"
	datasimulator "mops/internal/data_simulator"
	env "mops/internal/env"
	"mops/internal/logging"
	"mops/internal/metrics"
	models "mops/internal/models"
	"os"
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
	controllerURL := getEnvWithError("IOT_CONTROLLER_URL")

	if err := errors.Join(errs...); err != nil {
		logging.Fatal("failed to load variables from env", err)
	}

	cfg, err := models.NewConfig(pathToCfg)
	if err != nil {
		logging.Fatal("failed to load config", err)
	}

	closeLog, err := logging.Init("data_simulator", cfg.Logging)
	if err != nil {
		slog.Error("failed to initialize logging", "error", err)
		os.Exit(1)
	}
	defer closeLog()
	stopMetrics := metrics.Start()
	defer stopMetrics()
	slog.Info("service starting")

	datasimulator.Process(controllerURL, cfg)
}
