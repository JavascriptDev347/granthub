package middleware

import (
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

// LogRequests har so'rov uchun bitta log qatori yozadi.
func LogRequests() fiber.Handler {
	return func(c fiber.Ctx) error {
		startedAt := time.Now()
		err := c.Next()

		// Fiber xatoni odatda barcha middleware tugagach javobga aylantiradi.
		// Shu yerda aylantirmasak, logga 404 o'rniga 200 yozilib qoladi.
		if err != nil {
			if handlerErr := c.App().ErrorHandler(c, err); handlerErr != nil {
				return handlerErr
			}
		}

		status := c.Response().StatusCode()
		attrs := []any{
			"method", c.Method(),
			"path", c.Path(),
			"status", status,
			"duration_ms", time.Since(startedAt).Milliseconds(),
			"request_id", requestid.FromContext(c),
		}
		if err != nil {
			attrs = append(attrs, "error", err)
		}

		level := slog.LevelInfo
		if status >= fiber.StatusInternalServerError {
			level = slog.LevelError
		}
		slog.Log(c.Context(), level, "http so'rov", attrs...)

		return nil
	}
}
