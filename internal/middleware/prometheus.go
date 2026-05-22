package middleware

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/prometheus/common/expfmt"

	"project/internal/metrics"
)

func PrometheusMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		metrics.HTTPRequestsInFlight.Inc()
		defer metrics.HTTPRequestsInFlight.Dec()

		start := time.Now()

		err := c.Next()

		duration := time.Since(start).Seconds()

		status := c.Response().StatusCode()
		statusStr := strconv.Itoa(status)

		method := c.Method()
		path := c.Route().Path

		metrics.HTTPRequestsTotal.WithLabelValues(method, path, statusStr).Inc()
		metrics.HTTPRequestDuration.WithLabelValues(method, path, statusStr).Observe(duration)

		return err
	}
}

func PrometheusHandler() fiber.Handler {
	return func(c fiber.Ctx) error {
		registry := metrics.GetRegistry()
		if registry == nil {
			return c.Status(fiber.StatusInternalServerError).SendString("Prometheus metrics not initialized")
		}

		metricFamilies, err := registry.Gather()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString("Error gathering metrics: " + err.Error())
		}

		c.Set("Content-Type", string(expfmt.FmtText))

		encoder := expfmt.NewEncoder(c.Response().BodyWriter(), expfmt.FmtText)
		for _, mf := range metricFamilies {
			if err := encoder.Encode(mf); err != nil {
				return c.Status(fiber.StatusInternalServerError).SendString("Error encoding metrics: " + err.Error())
			}
		}

		return c.SendStatus(fiber.StatusOK)
	}
}
