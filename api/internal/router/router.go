package router

import (
	"github.com/JavascriptDev347/granthub.git/package/health"
	"github.com/gofiber/fiber/v3"
)

type Dependencies struct {
	Health *health.Handler
}

func New(deps Dependencies) *fiber.App {
	app := fiber.New(fiber.Config{AppName: "granthub-api"})

	app.Get("/health/live", deps.Health.Live)
	app.Get("/health/ready", deps.Health.Ready)

	return app
}
