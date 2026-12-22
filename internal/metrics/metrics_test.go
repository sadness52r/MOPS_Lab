package metrics

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"strings"
)

func TestInstrumentRecordsResponseAndDuration(t *testing.T) {
	before := testutil.ToFloat64(Requests.WithLabelValues("post", "202"))
	handler := Instrument(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/telemetry", nil))
	if response.Code != http.StatusAccepted {
		t.Fatalf("status = %d", response.Code)
	}
	if delta := testutil.ToFloat64(Requests.WithLabelValues("post", "202")) - before; delta != 1 {
		t.Fatalf("request counter delta = %v", delta)
	}
	scrape := httptest.NewRecorder()
	promhttp.HandlerFor(prometheus.DefaultGatherer, promhttp.HandlerOpts{}).ServeHTTP(scrape, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if scrape.Code != http.StatusOK {
		t.Fatalf("scrape status = %d", scrape.Code)
	}
	for _, metric := range []string{"mops_http_request_duration_seconds_count{method=\"post\"} 1", "go_goroutines"} {
		if !strings.Contains(scrape.Body.String(), metric) {
			t.Errorf("missing metric %s", metric)
		}
	}
}
