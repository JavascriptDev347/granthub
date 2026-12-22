package router

import (
	"github.com/JavascriptDev347/granthub.git/internal/handler"
	"github.com/JavascriptDev347/granthub.git/internal/i18n"
	"github.com/JavascriptDev347/granthub.git/internal/middleware"
	"github.com/JavascriptDev347/granthub.git/internal/validation"
	"github.com/JavascriptDev347/granthub.git/package/health"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

type Dependencies struct {
	Health     *health.Handler
	Translator *i18n.Translator
}

func New(deps Dependencies) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:         "granthub-api",
		ErrorHandler:    handler.NewErrorHandler(deps.Translator),
		StructValidator: validation.New(),
	})

	// Tartib muhim: har biri o'zidan keyingilarini o'rab oladi.
	app.Use(requestid.New())
	app.Use(middleware.LogRequests())
	app.Use(middleware.DetectLanguage(deps.Translator))
	app.Use(middleware.Recover())
	app.Get("/health/live", deps.Health.Live)
	app.Get("/health/ready", deps.Health.Ready)

	return app
}
