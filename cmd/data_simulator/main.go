package main

import (
	"errors"
	"log"
	datasimulator "mops/internal/data_simulator"
	env "mops/internal/env"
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
	controllerURL := getEnvWithError("IOT_CONTROLLER_URL")

	if err := errors.Join(errs...); err != nil {
		log.Fatalf("failed to load variables from env: %v", err)
	}

	cfg, err := models.NewConfig(pathToCfg)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	datasimulator.Process(controllerURL, cfg)
}
