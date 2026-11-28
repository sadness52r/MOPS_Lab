package datasimulator

import (
	"os"
	"time"

	"gopkg.in/yaml.v2"
)

type Config struct {
	IoTCount uint64        `yaml:"iot_count"`
	Delay    time.Duration `yaml:"delay"`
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
