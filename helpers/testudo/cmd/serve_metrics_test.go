//go:build !slim

package cmd

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServeMetrics(t *testing.T) {
	s := testServer(nil, nil)

	get(s, "/options")
	get(s, "/options")
	get(s, "/find/persons?n=1")
	get(s, "/no/such/path")
	post := httptest.NewRecorder()
	s.handler().ServeHTTP(post, httptest.NewRequest(http.MethodPost, "/find/persons", nil))
	get(s, "/metrics")

	rec := get(s, "/metrics")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/plain") {
		t.Errorf("Content-Type = %q, want the Prometheus text format", got)
	}
	body := rec.Body.String()

	for _, want := range []string{
		`testudo_http_requests_total{code="200",handler="/options"} 2`,
		`testudo_http_requests_total{code="400",handler="/find/persons"} 1`,
		// An unknown path and a POST match no endpoint.
		`testudo_http_requests_total{code="404",handler="none"} 1`,
		`testudo_http_requests_total{code="405",handler="none"} 1`,
		// The Go runtime metrics.
		"go_goroutines ",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("metrics do not have %s:\n%s", want, body)
		}
	}
	// Prometheus's own requests are not counted.
	if strings.Contains(body, `handler="/metrics"`) {
		t.Errorf("metrics count the requests for /metrics:\n%s", body)
	}
}
