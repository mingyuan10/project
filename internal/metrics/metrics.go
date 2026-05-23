package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

type Config struct {
	Namespace string
	Subsystem string
}

type Metrics struct {
	HTTPRequestsTotal      *prometheus.CounterVec
	HTTPRequestDuration    *prometheus.HistogramVec
	HTTPRequestsInFlight   prometheus.Gauge
	registry               *prometheus.Registry
}

func New(cfg Config) *Metrics {
	m := &Metrics{
		registry: prometheus.NewRegistry(),
	}

	prefix := metricPrefix(cfg.Namespace, cfg.Subsystem)

	m.HTTPRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: buildName(prefix, "http_requests_total"),
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	m.HTTPRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    buildName(prefix, "http_request_duration_seconds"),
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path", "status"},
	)

	m.HTTPRequestsInFlight = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: buildName(prefix, "http_requests_in_flight"),
			Help: "Current number of HTTP requests being processed",
		},
	)

	m.registry.MustRegister(m.HTTPRequestsTotal)
	m.registry.MustRegister(m.HTTPRequestDuration)
	m.registry.MustRegister(m.HTTPRequestsInFlight)

	m.registry.MustRegister(prometheus.NewGoCollector())
	m.registry.MustRegister(prometheus.NewProcessCollector(prometheus.ProcessCollectorOpts{}))

	return m
}

func (m *Metrics) Registry() *prometheus.Registry {
	return m.registry
}

func metricPrefix(namespace, subsystem string) string {
	if namespace == "" && subsystem == "" {
		return ""
	}
	if namespace != "" && subsystem != "" {
		return namespace + "_" + subsystem
	}
	if namespace != "" {
		return namespace
	}
	return subsystem
}

func buildName(prefix, name string) string {
	if prefix == "" {
		return name
	}
	return prefix + "_" + name
}
