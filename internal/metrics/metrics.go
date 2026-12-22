package metrics

import (
	"context"
	"log/slog"
	"mops/internal/logging"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	Requests = promauto.NewCounterVec(prometheus.CounterOpts{Name: "mops_http_requests_total", Help: "Telemetry HTTP requests by method and response code."}, []string{"method", "code"})
	Duration = promauto.NewHistogramVec(prometheus.HistogramOpts{Name: "mops_http_request_duration_seconds", Help: "Telemetry HTTP request duration.", Buckets: prometheus.DefBuckets}, []string{"method"})
	Sent     = promauto.NewCounterVec(prometheus.CounterOpts{Name: "mops_simulator_messages_total", Help: "Simulator send attempts by outcome."}, []string{"outcome"})
	Rules    = promauto.NewCounterVec(prometheus.CounterOpts{Name: "mops_rule_messages_total", Help: "Rule engine messages by outcome: processed, invalid or error."}, []string{"outcome"})
	Results  = promauto.NewCounterVec(prometheus.CounterOpts{Name: "mops_rule_results_total", Help: "Persisted rule results by status."}, []string{"status"})
)

func Instrument(next http.Handler) http.Handler {
	return promhttp.InstrumentHandlerCounter(Requests, promhttp.InstrumentHandlerDuration(Duration, next))
}

func Start() func() {
	address := os.Getenv("METRICS_ADDRESS")
	if address == "" {
		address = ":9091"
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		logging.Fatal("listen for metrics", err)
	}
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", promhttp.Handler())
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		slog.Info("metrics listening", "address", address)
		if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
			logging.Fatal("metrics server failed", err)
		}
	}()
	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			slog.Error("metrics shutdown failed", "error", err)
		}
	}
}
