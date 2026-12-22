package middleware

import (
	"log/slog"
	"runtime/debug"

	"github.com/gofiber/fiber/v3"
	fiberrecover "github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

// Recover panic'ni xatoga aylantiradi: bitta so'rovdagi panic
// butun serverni o'chirmaydi, mijoz oddiy 500 oladi.
func Recover() fiber.Handler {
	return fiberrecover.New(fiberrecover.Config{
		EnableStackTrace: true,
		StackTraceHandler: func(c fiber.Ctx, recovered any) {
			slog.ErrorContext(c.Context(), "panic",
				"panic", recovered,
				"request_id", requestid.FromContext(c),
				"stack", string(debug.Stack()),
			)
		},
	})
}
