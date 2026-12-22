package config

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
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
}

func Load() (*Config, error) {
	// .env faqat lokal ishda bo'ladi, serverda bo'lmasligi xato emas.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("load .env: %w", err)
	}

	cfg := &Config{
		Environment: getenv("APP_ENV", "development"),
		HTTPAddr:    getenv("HTTP_ADDR", ":8082"),
		DatabaseURL: getenv("DATABASE_URL", ""),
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

	return errors.Join(errs...)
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
