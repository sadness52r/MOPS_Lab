package main

import (
	"log"
	datasimulator "mops/internal/data_simulator"
	env "mops/internal/env"
	models "mops/internal/models"
)

func main() {
	pathToCfg, err := env.GetEnv("PATH_TO_CFG")
	if err != nil {
		return
	}
	controllerURL, err := env.GetEnv("IOT_CONTROLLER_URL")
	if err != nil {
		return
	}

	cfg, err := models.NewConfig(pathToCfg)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	datasimulator.Process(controllerURL, cfg)
}
