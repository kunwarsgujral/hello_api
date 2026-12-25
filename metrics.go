package main

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// The _count series of this histogram is also the request counter.
var requestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
	Name:    "http_request_duration_seconds",
	Help:    "Time spent handling HTTP requests.",
	Buckets: []float64{.0001, .00025, .0005, .001, .0025, .005, .01, .025, .05, .1, .25, .5, 1},
}, []string{"method", "route", "code"})

type statusRecorder struct {
	http.ResponseWriter
	code int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.code = code
	r.ResponseWriter.WriteHeader(code)
}

// withMetrics records every request. It labels by route pattern, not raw URL,
// so callers cannot create unlimited time series.
func withMetrics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, code: http.StatusOK}
		next.ServeHTTP(rec, r)

		method, route := "other", "unmatched"
		if r.Pattern != "" { // set by ServeMux when a route matches
			method = r.Method
			_, route, _ = strings.Cut(r.Pattern, " ")
			route = strings.TrimSuffix(route, "{$}")
		}
		elapsed := time.Since(start)
		requestDuration.WithLabelValues(method, route, strconv.Itoa(rec.code)).Observe(elapsed.Seconds())
		slog.Debug("request", "method", r.Method, "path", r.URL.Path, "code", rec.code, "duration", elapsed.String())
	})
}

func newMetricsHandler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", promhttp.Handler())
	return mux
}
