package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/JavascriptDev347/granthub.git/internal/cache"
	"github.com/JavascriptDev347/granthub.git/internal/config"
	"github.com/JavascriptDev347/granthub.git/internal/database"
	"github.com/JavascriptDev347/granthub.git/internal/email"
	"github.com/JavascriptDev347/granthub.git/internal/i18n"
	"github.com/JavascriptDev347/granthub.git/internal/repository/postgres"
	"github.com/JavascriptDev347/granthub.git/internal/router"
	"github.com/JavascriptDev347/granthub.git/internal/service"
	"github.com/JavascriptDev347/granthub.git/package/hasher"
	"github.com/JavascriptDev347/granthub.git/package/health"
	"github.com/JavascriptDev347/granthub.git/package/logger"
	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/errgroup"
)

const shutdownTimeout = 15 * time.Second

// @title        GrantHub API
// @version      1.0
// @description  Grantga ariza topshirish va ko'rib chiqish. Xato matnlari tili Accept-Language orqali tanlanadi.
// @BasePath     /api/v1
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Qiymat: Bearer <access_token>
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx)
	stop()

	if err != nil {
		slog.Error("server xato bilan to'xtadi", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	logger.Setup(cfg.LogLevel, cfg.Environment)

	translator, err := i18n.NewTranslator()
	if err != nil {
		return fmt.Errorf("i18n: %w", err)
	}

	pool, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer pool.Close()

	redisClient, err := cache.NewRedisClient(ctx, cfg.RedisURL)
	if err != nil {
		return fmt.Errorf("redis: %w", err)
	}
	defer func() { _ = redisClient.Close() }()

	app, errorWireApp := wireApplication(cfg, translator, pool, redisClient)
	if errorWireApp != nil {
		return fmt.Errorf("wireApplication: %w", errorWireApp)
	}

	return serve(ctx, app, cfg.HTTPAddr)
}

// wireApplication barcha qismlarni bir-biriga ulaydi:
// repository -> service -> router.
func wireApplication(
	cfg *config.Config,
	translator *i18n.Translator,
	pool *pgxpool.Pool,
	redisClient *redis.Client,
) (*fiber.App, error) {
	userRepository := postgres.NewUserRepository(pool)
	refreshTokenRepository := postgres.NewRefreshTokenRepository(pool)
	roleRepository := postgres.NewRoleRepository(pool)
	permissionRepository := postgres.NewPermissionRepository(pool)
	applicationCache := cache.NewRedisCache(redisClient)
	passwordHasher := hasher.NewArgon2ID()
	emailSender := email.NewSender(email.Config{
		Address:  cfg.Email,
		Password: cfg.EmailPassword,
		Host:     cfg.SMTPHost,
		Port:     cfg.SMTPPort,
	}, translator)

	userService := service.NewUserService(userRepository, roleRepository, refreshTokenRepository, applicationCache, passwordHasher, emailSender)
	authorizationService := service.NewAuthorizationService(permissionRepository)
	authService, err := service.NewAuthService(
		userRepository,
		refreshTokenRepository,
		passwordHasher,
		roleRepository,
		cfg.JWTSecret,
		15*time.Minute,
		7*24*time.Hour,
	)
	if err != nil {
		return nil, fmt.Errorf("auth service: %w", err)
	}

	return router.New(router.Dependencies{
		HealthCheckers: []health.Checker{
			{Name: "postgres", Check: pool.Ping},
			{Name: "redis", Check: func(ctx context.Context) error { return redisClient.Ping(ctx).Err() }},
		},
		Translator:           translator,
		UserService:          userService,
		AuthService:          authService,
		AuthorizationService: authorizationService,
		// Production'da API ro'yxati hammaga ochiq turmaydi.
		SwaggerEnabled: cfg.Environment == "development",
	}), nil
}

// serve HTTP serverni yuritadi va ctx bekor bo'lganda toza to'xtatadi.
func serve(ctx context.Context, app *fiber.App, addr string) error {
	group, groupCtx := errgroup.WithContext(ctx)

	group.Go(func() error {
		slog.Info("server ishga tushmoqda", "addr", addr)
		if err := app.Listen(addr, fiber.ListenConfig{DisableStartupMessage: true}); err != nil {
			return fmt.Errorf("listen: %w", err)
		}
		return nil
	})

	group.Go(func() error {
		<-groupCtx.Done()
		slog.Info("server to'xtatilmoqda")

		// ctx bu paytda bekor bo'lgan, shuning uchun yangi context olinadi.
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()

		if err := app.ShutdownWithContext(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
		return nil
	})

	return group.Wait()
}
