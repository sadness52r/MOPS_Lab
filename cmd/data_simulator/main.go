package main

import (
	datasimulator "cmd/data_simulator/main.go/internal/data_simulator"
	"log"
)

const PATH_TO_CFG = "config.yml"

func main() {
	cfg, err := datasimulator.NewConfig(PATH_TO_CFG)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	datasimulator.Process(cfg)
}
