package logging

import (
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
)

func TestJSONLogAndLevel(t *testing.T) {
	previous := slog.Default()
	defer slog.SetDefault(previous)
	dir := t.TempDir()
	closeLog, err := Init("test_service", Config{Level: "WARN", Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	slog.Info("filtered")
	slog.Error("database unavailable", "thing_id", 42)
	closeLog()
	data, err := os.ReadFile(filepath.Join(dir, "test_service.json"))
	if err != nil {
		t.Fatal(err)
	}
	var event map[string]any
	if err := json.Unmarshal(data, &event); err != nil {
		t.Fatal(err)
	}
	if event["service"] != "test_service" || event["level"] != "ERROR" || event["thing_id"] != float64(42) {
		t.Fatalf("unexpected event: %v", event)
	}
}

func TestInvalidLevel(t *testing.T) {
	if _, err := Init("test_service", Config{Level: "invalid"}); err == nil {
		t.Fatal("expected invalid level error")
	}
}
