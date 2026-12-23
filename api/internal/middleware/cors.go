package middleware

import (
	"net/url"
	"strings"

	"github.com/gofiber/fiber/v3"
	fiberCORS "github.com/gofiber/fiber/v3/middleware/cors"
)

// NewCORS builds the CORS handler from the configured allow-list. Loopback
// origins (localhost / 127.0.0.1 / ::1) are only auto-allowed when
// allowLoopbackOrigins is true (development); in production the allow-list is
// the sole source of permitted origins so the API is never opened to the world.
func NewCORS(allowOriginsValue string, allowLoopbackOrigins bool) fiber.Handler {
	allowOriginsList := make([]string, 0)
	for _, allowOrigin := range strings.Split(allowOriginsValue, ",") {
		trimmedAllowOrigin := strings.TrimSpace(allowOrigin)
		if trimmedAllowOrigin == "" {
			continue
		}
		allowOriginsList = append(allowOriginsList, trimmedAllowOrigin)
	}

	var allowOriginsFunc func(string) bool
	if allowLoopbackOrigins {
		allowOriginsFunc = isLocalhostOrigin
	}

	return fiberCORS.New(fiberCORS.Config{
		AllowOrigins:     allowOriginsList,
		AllowOriginsFunc: allowOriginsFunc,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Accept", "Authorization", "Content-Type", "X-Request-ID"},
		ExposeHeaders: []string{
			"X-Request-ID",
			"X-Total-Count",
			"X-Page",
			"X-Page-Size",
			"X-Total-Pages",
			"RateLimit-Limit",
			"RateLimit-Remaining",
			"RateLimit-Reset",
			"Retry-After",
		},
	})
}

func isLocalhostOrigin(origin string) bool {
	parsedOrigin, parseError := url.Parse(origin)
	if parseError != nil || parsedOrigin.Host == "" {
		return false
	}

	hostname := parsedOrigin.Hostname()
	return hostname == "localhost" || hostname == "127.0.0.1" || hostname == "::1"
}
