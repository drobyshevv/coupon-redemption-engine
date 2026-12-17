package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

type Collector struct {
	RedemptionsTotal    *prometheus.CounterVec
	RedemptionFailures  *prometheus.CounterVec
	HTTPRequestDuration *prometheus.HistogramVec
}

func NewCollector() *Collector {
	c := &Collector{
		RedemptionsTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "coupon_redemptions_total",
				Help: "Total number of successful redemptions by action type",
			},
			[]string{"action"},
		),

		RedemptionFailures: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "coupon_redemption_failures_total",
				Help: "Total number of failed redemption attempts by reason",
			},
			[]string{"reason"},
		),

		HTTPRequestDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "http_request_duration_seconds",
				Help:    "HTTP request latency in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"method", "path", "status"},
		),
	}

	prometheus.MustRegister(c.RedemptionsTotal)
	prometheus.MustRegister(c.RedemptionFailures)
	prometheus.MustRegister(c.HTTPRequestDuration)

	return c
}
