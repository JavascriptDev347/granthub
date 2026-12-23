package config

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/mail"
	"net/url"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Environment string
	LogLevel    slog.Level
	HTTPAddr    string
	DatabaseURL string
	JWTSecret   string

	RedisURL string

	Email         string
	EmailPassword string
	SMTPHost      string
	SMTPPort      string
}

func Load() (*Config, error) {
	// .env faqat lokal ishda bo'ladi, serverda bo'lmasligi xato emas.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("load .env: %w", err)
	}

	cfg := &Config{
		Environment:   getenv("APP_ENV", "development"),
		HTTPAddr:      getenv("HTTP_ADDR", ":8082"),
		DatabaseURL:   getenv("DATABASE_URL", ""),
		RedisURL:      getenv("REDIS_URL", ""),
		Email:         getenv("EMAIL", ""),
		EmailPassword: getenv("EMAIL_PASSWORD", ""),
		SMTPHost:      getenv("SMTP_HOST", "smtp.gmail.com"),
		SMTPPort:      getenv("SMTP_PORT", "587"),
		JWTSecret:     getenv("JWT_SECRET", ""),
	}

	if err := cfg.LogLevel.UnmarshalText([]byte(getenv("LOG_LEVEL", "info"))); err != nil {
		return nil, fmt.Errorf("LOG_LEVEL: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil

}

func (c *Config) validate() error {
	var errs []error

	if c.Environment != "development" && c.Environment != "production" {
		errs = append(errs, fmt.Errorf("APP_ENV: development yoki production bo'lishi kerak, hozir %q", c.Environment))
	}

	if err := validateDatabaseURL(c.DatabaseURL); err != nil {
		errs = append(errs, fmt.Errorf("DATABASE_URL: %w", err))
	}

	if err := validateURL(c.RedisURL, "redis", "rediss"); err != nil {
		errs = append(errs, fmt.Errorf("REDIS_URL: %w", err))
	}
	if address, err := mail.ParseAddress(c.Email); err != nil || address.Address != c.Email {
		errs = append(errs, errors.New("EMAIL: to'g'ri email yozing"))
	}
	if c.EmailPassword == "" {
		errs = append(errs, errors.New("EMAIL_PASSWORD: qiymat berilmagan"))
	}

	if len(c.JWTSecret) < 32 {
		errs = append(errs, errors.New("JWT_SECRET: kamida 32 belgi bo'lishi kerak"))
	}

	return errors.Join(errs...)
}

func validateURL(raw string, schemes ...string) error {
	if raw == "" {
		return errors.New("qiymat berilmagan")
	}

	// url.Parse xatosi ichida to'liq URL, demak parol ham bo'ladi.
	// Shuning uchun asl xatoni qaytarmaymiz.
	parsed, err := url.Parse(raw)
	if err != nil {
		return errors.New("URL formati noto'g'ri")
	}

	for _, scheme := range schemes {
		if parsed.Scheme == scheme {
			if parsed.Host == "" {
				return errors.New("host yo'q")
			}
			return nil
		}
	}

	return fmt.Errorf("%s:// bilan boshlanishi kerak", schemes[0])
}

func validateDatabaseURL(raw string) error {
	if raw == "" {
		return errors.New("qiymat berilmagan")
	}

	// url.Parse xatosi ichida to'liq URL, demak parol ham bo'ladi.
	// Shuning uchun asl xatoni qaytarmaymiz.
	parsed, err := url.Parse(raw)
	if err != nil {
		return errors.New("URL formati noto'g'ri")
	}

	if parsed.Scheme != "postgres" && parsed.Scheme != "postgresql" {
		return errors.New("postgres:// bilan boshlanishi kerak")
	}
	if parsed.Host == "" || strings.Trim(parsed.Path, "/") == "" {
		return errors.New("host yoki baza nomi yo'q")
	}

	return nil
}

func getenv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
