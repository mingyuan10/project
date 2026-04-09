package middleware

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/prometheus/common/expfmt"

	"project/pkg/metrics"
)

// PrometheusMiddleware 返回 Prometheus 指标收集中间件
func PrometheusMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		// 增加正在处理的请求数
		metrics.HTTPRequestsInFlight.Inc()
		defer metrics.HTTPRequestsInFlight.Dec()

		start := time.Now()

		// 处理请求
		err := c.Next()

		// 计算请求耗时
		duration := time.Since(start).Seconds()

		// 获取状态码
		status := c.Response().StatusCode()
		statusStr := strconv.Itoa(status)

		// 获取请求方法和路径
		method := c.Method()
		path := c.Route().Path

		// 记录指标
		metrics.HTTPRequestsTotal.WithLabelValues(method, path, statusStr).Inc()
		metrics.HTTPRequestDuration.WithLabelValues(method, path, statusStr).Observe(duration)

		return err
	}
}

// PrometheusHandler 返回 Prometheus 指标暴露处理器
func PrometheusHandler() fiber.Handler {
	return func(c fiber.Ctx) error {
		// 获取 Prometheus 注册表
		registry := metrics.GetRegistry()
		if registry == nil {
			return c.Status(fiber.StatusInternalServerError).SendString("Prometheus metrics not initialized")
		}

		// 收集所有指标
		metricFamilies, err := registry.Gather()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString("Error gathering metrics: " + err.Error())
		}

		// 设置响应头
		c.Set("Content-Type", string(expfmt.FmtText))

		// 序列化并写入指标
		encoder := expfmt.NewEncoder(c.Response().BodyWriter(), expfmt.FmtText)
		for _, mf := range metricFamilies {
			if err := encoder.Encode(mf); err != nil {
				return c.Status(fiber.StatusInternalServerError).SendString("Error encoding metrics: " + err.Error())
			}
		}

		return c.SendStatus(fiber.StatusOK)
	}
}
