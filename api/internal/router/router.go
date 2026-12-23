package router

import (
	_ "github.com/JavascriptDev347/granthub.git/docs"
	"github.com/JavascriptDev347/granthub.git/internal/handler"
	v1 "github.com/JavascriptDev347/granthub.git/internal/handler/api/v1"
	"github.com/JavascriptDev347/granthub.git/internal/i18n"
	"github.com/JavascriptDev347/granthub.git/internal/middleware"
	"github.com/JavascriptDev347/granthub.git/internal/service"
	"github.com/JavascriptDev347/granthub.git/internal/validation"
	"github.com/JavascriptDev347/granthub.git/package/health"

	"github.com/gofiber/contrib/v3/swaggo"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

type Dependencies struct {
	HealthCheckers       []health.Checker
	Translator           *i18n.Translator
	UserService          *service.UserService
	AuthService          *service.AuthService
	AuthorizationService *service.AuthorizationService
	SwaggerEnabled       bool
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
	healthHandler := health.NewHandler(deps.HealthCheckers...)
	app.Get("/health/live", healthHandler.Live)
	app.Get("/health/ready", healthHandler.Ready)

	if deps.SwaggerEnabled {
		app.Get("/swagger/*", swaggo.New(swaggo.Config{Title: "GrantHub API"}))
	}
	apiV1 := app.Group("/api/v1")
	registerAuthRoutes(apiV1, deps)
	registerUserRoutes(apiV1, deps)

	return app
}

func registerAuthRoutes(apiV1 fiber.Router, deps Dependencies) {
	authHandler := v1.NewAuthHandler(deps.UserService, deps.AuthService)
	userHandler := v1.NewUserHandler(deps.UserService)

	apiV1.Post("/auth/register", authHandler.Register)
	apiV1.Post("/auth/activate", userHandler.Activate)
	apiV1.Post("/auth/resend-otp", userHandler.ResendOtp)
	apiV1.Post("/auth/login", authHandler.Login)
	apiV1.Post("/auth/refresh", authHandler.Refresh)
	apiV1.Post("/auth/logout", authHandler.Logout)

	// authenticate routes
	authenticate := middleware.NewAuthenticate(deps.AuthService)
	apiV1.Get("/auth/me", authenticate, userHandler.Me)
	apiV1.Put("/update/me", authenticate, userHandler.Update)
}

func registerUserRoutes(apiV1 fiber.Router, deps Dependencies) {
	userHandler := v1.NewUserHandler(deps.UserService)

	authenticate := middleware.NewAuthenticate(deps.AuthService)
	usersManage := middleware.RequirePermission(deps.AuthorizationService, "users", "manage")

	apiV1.Get("/users", authenticate, usersManage, userHandler.List)
	apiV1.Get("/users/:id", authenticate, usersManage, userHandler.FindByID)
	apiV1.Get("/users/:id/roles", authenticate, usersManage, userHandler.ListRoles)
	apiV1.Post("/users/:id/roles", authenticate, usersManage, userHandler.AddRole)
	apiV1.Delete("/users/:id/roles/:role_name", authenticate, usersManage, userHandler.RemoveRole)
}
