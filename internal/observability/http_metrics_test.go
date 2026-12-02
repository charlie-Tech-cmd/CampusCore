package observability

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPMetricsExposeRequestCountAndDuration(t *testing.T) {
	metrics := NewHTTPMetrics()
	handler := metrics.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
	}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/resource", nil))

	scrape := httptest.NewRecorder()
	metrics.Handler().ServeHTTP(scrape, httptest.NewRequest(http.MethodGet, "/metrics", nil))

	for _, expected := range []string{
		`campuscore_http_requests_total{code="201",method="get"} 1`,
		`campuscore_http_request_duration_seconds_count{code="201",method="get"} 1`,
	} {
		if !strings.Contains(scrape.Body.String(), expected) {
			t.Errorf("metrics output missing %q:\n%s", expected, scrape.Body.String())
		}
	}
}
