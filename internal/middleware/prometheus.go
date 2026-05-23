package middleware

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/prometheus/common/expfmt"

	"project/internal/metrics"
)

func PrometheusMiddleware(m *metrics.Metrics) fiber.Handler {
	return func(c fiber.Ctx) error {
		m.HTTPRequestsInFlight.Inc()
		defer m.HTTPRequestsInFlight.Dec()

		start := time.Now()

		err := c.Next()

		duration := time.Since(start).Seconds()

		status := c.Response().StatusCode()
		statusStr := strconv.Itoa(status)
		method := c.Method()
		path := c.Route().Path

		m.HTTPRequestsTotal.WithLabelValues(method, path, statusStr).Inc()
		m.HTTPRequestDuration.WithLabelValues(method, path, statusStr).Observe(duration)

		return err
	}
}

func PrometheusHandler(m *metrics.Metrics) fiber.Handler {
	return func(c fiber.Ctx) error {
		metricFamilies, err := m.Registry().Gather()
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

		return nil
	}
}
