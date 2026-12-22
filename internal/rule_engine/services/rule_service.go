package services

import (
	"fmt"
	"log/slog"
	"mops/internal/metrics"
	models "mops/internal/models"
	repositories "mops/internal/rule_engine/repositories"
)

type RuleService struct {
	repository *repositories.RuleRepository
	rules      []models.Rule
	counts     []int
}

func NewRuleService(repository *repositories.RuleRepository, rules []models.Rule) (*RuleService, error) {
	for i, rule := range rules {
		switch rule.Operator {
		case ">", ">=", "<", "<=", "==", "!=":
		default:
			return nil, fmt.Errorf("rule %d: unsupported operator %q", i+1, rule.Operator)
		}
		if rule.Packets < 1 {
			return nil, fmt.Errorf("rule %d: packets must be positive", i+1)
		}
	}

	return &RuleService{repository: repository, rules: rules, counts: make([]int, len(rules))}, nil
}

func (s *RuleService) ProcessMessage(message models.TelemetryMessage) error {
	counts := append([]int(nil), s.counts...)
	status := "accepted"
	for i, rule := range s.rules {
		if rule.ThingID != message.ThingID {
			continue
		}

		if matches(message.Value, rule.Operator, rule.Value) {
			if counts[i] < rule.Packets {
				counts[i]++
			}
		} else {
			counts[i] = 0
		}

		if counts[i] < rule.Packets {
			status = "declined"
		}
	}

	if err := s.repository.AddResultIntoDatabase(models.RuleResult{ID: message.ThingID, Status: status}); err != nil {
		return fmt.Errorf("add rule result into database: %w", err)
	}
	metrics.Results.WithLabelValues(status).Inc()
	s.counts = counts
	slog.Debug("rule result stored", "thing_id", message.ThingID, "status", status)
	return nil
}

func matches(value int, operator string, threshold int) bool {
	switch operator {
	case ">":
		return value > threshold
	case ">=":
		return value >= threshold
	case "<":
		return value < threshold
	case "<=":
		return value <= threshold
	case "==":
		return value == threshold
	case "!=":
		return value != threshold
	}
	return false
}
