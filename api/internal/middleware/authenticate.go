package middleware

import (
	"strings"

	"github.com/JavascriptDev347/granthub.git/internal/domain"
	"github.com/JavascriptDev347/granthub.git/internal/service"
	"github.com/gofiber/fiber/v3"
)

func NewAuthenticate(authService *service.AuthService) fiber.Handler {

	return func(c fiber.Ctx) error {
		rawToken, err := parseBearerToken(c.Get(fiber.HeaderAuthorization))
		if err != nil {
			return err
		}

		claims, errorAccessToken := authService.ValidateAccessToken(rawToken)
		if errorAccessToken != nil {
			return domain.ErrUnauthorized
		}

		c.Locals("user_id", claims.UserID)
		c.Locals("role_name", claims.RoleName)
		return c.Next()

	}
}

func parseBearerToken(header string) (string, error) {
	parts := strings.SplitN(strings.TrimSpace(header), " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", domain.ErrUnauthorized
	}

	rawToken := strings.TrimSpace(parts[1])
	if rawToken == "" {
		return "", domain.ErrUnauthorized
	}
	return rawToken, nil
}
