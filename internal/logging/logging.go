package logging

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

type Config struct {
	Level string `yaml:"level"`
	Dir   string `yaml:"dir"`
}

func Init(service string, cfg Config) (func(), error) {
	level := slog.LevelInfo
	if cfg.Level != "" {
		if err := level.UnmarshalText([]byte(cfg.Level)); err != nil {
			return nil, fmt.Errorf("invalid logging.level: %w", err)
		}
	}
	var output io.Writer = os.Stdout
	closeLog := func() {}
	if dir := cfg.Dir; dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("create log directory: %w", err)
		}
		file, err := os.OpenFile(filepath.Join(dir, service+".json"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			return nil, fmt.Errorf("open log file: %w", err)
		}
		output = io.MultiWriter(os.Stdout, file)
		closeLog = func() { _ = file.Close() }
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{Level: level})).With("service", service))
	return closeLog, nil
}

func Fatal(message string, err error) {
	slog.Error(message, "error", err)
	os.Exit(1)
}
