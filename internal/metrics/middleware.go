package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

func MetricsMiddleware(collector *Collector) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			ww := NewResponseWriterWrapper(w)

			next.ServeHTTP(ww, r)

			duration := time.Since(start).Seconds()

			rctx := chi.RouteContext(r.Context())
			pattern := rctx.RoutePattern()

			if pattern == "" {
				pattern = "unmatched"
			}

			collector.HTTPRequestDuration.WithLabelValues(
				r.Method,
				pattern,
				strconv.Itoa(ww.statusCode),
			).Observe(duration)
		})
	}
}
