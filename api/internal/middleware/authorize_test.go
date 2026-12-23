package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/JavascriptDev347/granthub.git/internal/domain"
	"github.com/JavascriptDev347/granthub.git/internal/service"
	"github.com/gofiber/fiber/v3"
)

// fakePermissions rol nomi -> ruxsatlari.
type fakePermissions map[string][]domain.Permission

func (f fakePermissions) FindByRoleName(_ context.Context, roleName string) ([]domain.Permission, error) {
	if roleName == "buzuq" {
		return nil, errors.New("baza ishlamayapti")
	}
	return f[roleName], nil
}

func TestRequirePermission(t *testing.T) {
	authorization := service.NewAuthorizationService(fakePermissions{
		domain.RoleCommission: {{Resource: "reviews", Action: "read"}, {Resource: "reviews", Action: "vote"}},
		domain.RoleChairman:   {{Resource: "reviews", Action: "read"}, {Resource: "reviews", Action: "decide"}},
	})

	tests := []struct {
		name, role string
		status     int
	}{
		{"ruxsati bor", domain.RoleCommission, http.StatusOK},
		{"shu resource, boshqa action", domain.RoleChairman, http.StatusForbidden},
		{"umuman ruxsati yo'q", domain.RoleApplicant, http.StatusForbidden},
		{"rol yo'q", "", http.StatusUnauthorized},
		{"baza xatosi ruxsat bermaydi", "buzuq", http.StatusInternalServerError},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			app := fiber.New(fiber.Config{ErrorHandler: func(c fiber.Ctx, err error) error {
				switch {
				case errors.Is(err, domain.ErrUnauthorized):
					return c.SendStatus(http.StatusUnauthorized)
				case errors.Is(err, domain.ErrForbidden):
					return c.SendStatus(http.StatusForbidden)
				default:
					return c.SendStatus(http.StatusInternalServerError)
				}
			}})

			// NewAuthenticate o'rniga: rolni qo'lda yozamiz.
			setRole := func(c fiber.Ctx) error {
				c.Locals("role_name", test.role)
				return c.Next()
			}
			app.Get("/vote", setRole, RequirePermission(authorization, "reviews", "vote"), func(c fiber.Ctx) error {
				return c.SendStatus(http.StatusOK)
			})

			result, err := app.Test(httptest.NewRequest(http.MethodGet, "/vote", nil))
			if err != nil {
				t.Fatal(err)
			}
			if result.StatusCode != test.status {
				t.Errorf("status %d, kutilgan %d", result.StatusCode, test.status)
			}
		})
	}
}
