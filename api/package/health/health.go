package health

import (
	"context"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"
)

const checkTimeout = 2 * time.Second

// Checker bitta tashqi bog'liqlikni (baza, Redis, NATS) tekshiradi.
type Checker struct {
	Name  string
	Check func(ctx context.Context) error
}

type response struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks,omitempty"`
}

type Handler struct {
	checkers []Checker
}

func NewHandler(checkers ...Checker) *Handler {
	return &Handler{checkers: checkers}
}

// Live jarayon tirikligini bildiradi, tashqi bog'liqliklarga qaramaydi.
func (h *Handler) Live(c fiber.Ctx) error {
	return c.JSON(response{Status: "ok"})
}

// Ready servis so'rov qabul qila olishini bildiradi.
func (h *Handler) Ready(c fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), checkTimeout)
	defer cancel()

	result := response{Status: "ok", Checks: make(map[string]string, len(h.checkers))}
	statusCode := fiber.StatusOK

	for _, checker := range h.checkers {
		if err := checker.Check(ctx); err != nil {
			// Xato matnida host yoki login bo'lishi mumkin, u faqat logga yoziladi.
			slog.ErrorContext(ctx, "readiness xatosi", "checker", checker.Name, "error", err)
			result.Checks[checker.Name] = "unavailable"
			result.Status = "unavailable"
			statusCode = fiber.StatusServiceUnavailable
			continue
		}
		result.Checks[checker.Name] = "ok"
	}

	return c.Status(statusCode).JSON(result)
}
