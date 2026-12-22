package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"mops/internal/metrics"
	models "mops/internal/models"
	repositories "mops/internal/rule_engine/repositories"
	services "mops/internal/rule_engine/services"
	"sync/atomic"
)

type RuleController struct {
	repository *repositories.RuleRepository
	service    *services.RuleService
	// for graceful shutdown
	stopping atomic.Bool
	done     chan error
}

func NewRuleController(service *services.RuleService, repository *repositories.RuleRepository) *RuleController {
	return &RuleController{service: service, repository: repository, done: make(chan error, 1)}
}

func (c *RuleController) ProcessMessages() (err error) {
	defer func() {
		c.done <- err
	}()
	for {
		delivery, ok := c.repository.NextMessage()
		if !ok {
			if c.stopping.Load() {
				return nil
			}
			return fmt.Errorf("rabbitmq consumer closed")
		}

		var message models.TelemetryMessage
		if err := json.Unmarshal(delivery.Body, &message); err != nil {
			metrics.Rules.WithLabelValues("invalid").Inc()
			slog.Warn("discard invalid telemetry message", "error", err)
			if err := delivery.Reject(false); err != nil {
				return fmt.Errorf("reject invalid message: %w", err)
			}
			continue
		}

		if message.Timestamp.IsZero() {
			metrics.Rules.WithLabelValues("invalid").Inc()
			slog.Warn("discard invalid telemetry message: timestamp is required")
			if err := delivery.Reject(false); err != nil {
				return fmt.Errorf("reject invalid message: %w", err)
			}
			continue
		}

		if err := c.service.ProcessMessage(message); err != nil {
			metrics.Rules.WithLabelValues("error").Inc()
			if nackErr := delivery.Nack(false, true); nackErr != nil {
				return errors.Join(err, fmt.Errorf("requeue message: %w", nackErr))
			}
			return err
		}

		if err := delivery.Ack(false); err != nil {
			metrics.Rules.WithLabelValues("error").Inc()
			return fmt.Errorf("acknowledge message: %w", err)
		}
		metrics.Rules.WithLabelValues("processed").Inc()
	}
}

func (c *RuleController) Shutdown(ctx context.Context) error {
	c.stopping.Store(true)
	stopped := make(chan error, 1)
	go func() {
		stopped <- c.repository.StopConsuming()
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-stopped:
		if err != nil {
			return err
		}
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-c.done:
		return err
	}
}
