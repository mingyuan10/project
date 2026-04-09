package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

var (
	// HTTPRequestsTotal HTTP 请求总数
	HTTPRequestsTotal *prometheus.CounterVec

	// HTTPRequestDuration HTTP 请求耗时
	HTTPRequestDuration *prometheus.HistogramVec

	// HTTPRequestsInFlight 当前正在处理的请求数
	HTTPRequestsInFlight prometheus.Gauge

	// registry Prometheus 注册表
	registry *prometheus.Registry
)

// Init 初始化 Prometheus 指标
func Init(namespace, subsystem string) {
	registry = prometheus.NewRegistry()

	// 构建指标名称前缀
	prefix := namespace
	if subsystem != "" {
		prefix = prefix + "_" + subsystem
	}

	// HTTP 请求总数计数器
	HTTPRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: prefix + "_http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	// HTTP 请求耗时直方图
	HTTPRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    prefix + "_http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path", "status"},
	)

	// 当前正在处理的请求数
	HTTPRequestsInFlight = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: prefix + "_http_requests_in_flight",
			Help: "Current number of HTTP requests being processed",
		},
	)

	// 注册指标
	registry.MustRegister(HTTPRequestsTotal)
	registry.MustRegister(HTTPRequestDuration)
	registry.MustRegister(HTTPRequestsInFlight)

	// 注册 Go 运行时指标
	registry.MustRegister(prometheus.NewGoCollector())
	registry.MustRegister(prometheus.NewProcessCollector(prometheus.ProcessCollectorOpts{}))
}

// GetRegistry 获取 Prometheus 注册表
func GetRegistry() *prometheus.Registry {
	return registry
}
