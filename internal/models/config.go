package models

import (
	"mops/internal/logging"
	"os"
	"time"

	"gopkg.in/yaml.v2"
)

type Config struct {
	Logging   logging.Config `yaml:"logging"`
	IoTCount  uint64         `yaml:"iot_count"`
	Delay     time.Duration  `yaml:"delay"`
	OpTimeout time.Duration  `yaml:"op_timeout"`
	Rules     []Rule         `yaml:"rules"`
}

func NewConfig(path string) (Config, error) {
	var cfg Config

	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}
