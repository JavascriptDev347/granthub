package middleware

import (
	"fmt"

	"github.com/JavascriptDev347/granthub.git/internal/domain"
	"github.com/JavascriptDev347/granthub.git/internal/service"
	"github.com/gofiber/fiber/v3"
)

func RequirePermission(authorization *service.AuthorizationService, action, resource string) fiber.Handler {
	return func(c fiber.Ctx) error {
		roleName, ok := c.Locals("role_name").(string)
		if !ok || roleName == "" {
			return domain.ErrUnauthorized
		}

		allowed, err := authorization.HasPermission(c.Context(), roleName, action, resource)
		if err != nil {
			return fmt.Errorf("requirePermission: %w", err)
		}

		if !allowed {
			return domain.ErrForbidden
		}

		return c.Next()
	}
}
