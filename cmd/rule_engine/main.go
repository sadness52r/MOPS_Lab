package main

import (
	"context"
	"errors"
	"log/slog"
	"mops/internal/logging"
	"mops/internal/metrics"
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
		logging.Fatal("failed to load variables from env", err)
	}

	cfg, err := models.NewConfig(pathToCfg)
	if err != nil {
		logging.Fatal("failed to load config", err)
	}

	closeLog, err := logging.Init("rule_engine", cfg.Logging)
	if err != nil {
		slog.Error("failed to initialize logging", "error", err)
		os.Exit(1)
	}
	defer closeLog()
	stopMetrics := metrics.Start()
	defer stopMetrics()
	slog.Info("service starting")

	ruleRepository, err := repositories.NewRuleRepository(mongoURI, rabbitURI, cfg)
	if err != nil {
		logging.Fatal("failed to init repository", err)
	}
	defer ruleRepository.Close()

	ruleService, err := services.NewRuleService(ruleRepository, cfg.Rules)
	if err != nil {
		logging.Fatal("failed to load rules", err)
	}

	controller := controllers.NewRuleController(ruleService, ruleRepository)

	// interruption handling
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		slog.Info("consuming telemetry")
		if err := controller.ProcessMessages(); err != nil {
			logging.Fatal("rule_engine failed", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.OpTimeout)
	defer cancel()

	if err := controller.Shutdown(shutdownCtx); err != nil {
		logging.Fatal("failed to stop rule_engine", err)
	}
}
