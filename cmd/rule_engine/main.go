package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	env "mops/internal/env"
	models "mops/internal/models"
	controllers "mops/internal/rule_engine/controllers"
	repositories "mops/internal/rule_engine/repositories"
	services "mops/internal/rule_engine/services"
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
	mongoURI := getEnvWithError("MONGO_URI")
	rabbitURI := getEnvWithError("RABBIT_URI")

	if err := errors.Join(errs...); err != nil {
		log.Fatalf("failed to load variables from env: %v", err)
	}

	cfg, err := models.NewConfig(pathToCfg)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	ruleRepository, err := repositories.NewRuleRepository(mongoURI, rabbitURI, cfg)
	if err != nil {
		log.Fatalf("failed to init repository: %v", err)
	}
	defer ruleRepository.Close()

	ruleService, err := services.NewRuleService(ruleRepository, cfg.Rules)
	if err != nil {
		log.Fatalf("failed to load rules: %v", err)
	}

	controller := controllers.NewRuleController(ruleService, ruleRepository)

	// interruption handling
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Print("rule_engine consuming telemetry")
		if err := controller.ProcessMessages(); err != nil {
			log.Fatalf("rule_engine failed: %v", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.OpTimeout)
	defer cancel()

	if err := controller.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("failed to stop rule_engine: %v", err)
	}
}
