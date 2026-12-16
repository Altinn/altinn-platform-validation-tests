package serve

// The metrics of testudo serve, at GET /metrics in the Prometheus text format:
// the requests it has answered, and the Go runtime and process metrics.

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// metricsPattern is the endpoint of the metrics. Its own requests, which come
// from Prometheus, are not counted.
const metricsPattern = "GET /metrics"

// serveMetrics are the metrics of one server. Each server has its own
// registry, so the tests do not count each other's requests.
type serveMetrics struct {
	registry *prometheus.Registry
	requests *prometheus.CounterVec
}

func newServeMetrics() *serveMetrics {
	m := &serveMetrics{
		registry: prometheus.NewRegistry(),
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "testudo_http_requests_total",
			Help: "HTTP requests answered by testudo serve, by endpoint and status code.",
		}, []string{"handler", "code"}),
	}
	m.registry.MustRegister(
		m.requests,
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)
	return m
}

// handler serves the metrics.
//
// @Summary		Metrics for Prometheus
// @Description	The metrics of testudo serve, such as testudo_http_requests_total, in the Prometheus text format.
// @Id				GetMetrics
// @Tags			Metrics
// @Produce		plain
// @Success		200	{string}	string	"The metrics."
// @Router			/metrics [get]
func (m *serveMetrics) handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
}

// count counts the requests next answers, by the endpoint they were routed to
// (for example /find/persons) and the status code. A request that matched no
// endpoint, such as an unknown path or a POST, is counted with the handler
// "none", so random paths do not each make a series of their own.
func (m *serveMetrics) count(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		// The mux sets r.Pattern to the endpoint it routed the request to,
		// such as "GET /find/persons", and leaves it empty if none matched.
		if r.Pattern == metricsPattern {
			return
		}
		handler := "none"
		if r.Pattern != "" {
			handler = r.Pattern
			if _, path, ok := strings.Cut(r.Pattern, " "); ok {
				handler = path
			}
		}
		m.requests.WithLabelValues(handler, strconv.Itoa(rec.status)).Inc()
	})
}

// statusRecorder remembers the status code of a response. A handler that
// writes the body without calling WriteHeader answers 200.
type statusRecorder struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (r *statusRecorder) WriteHeader(status int) {
	if !r.wroteHeader {
		r.status = status
		r.wroteHeader = true
	}
	r.ResponseWriter.WriteHeader(status)
}
