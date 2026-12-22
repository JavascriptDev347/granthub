package logger

import (
	"log/slog"
	"os"
)

// Setup butun dastur uchun standart slog loggerini sozlaydi.
// Production'da JSON, qolgan holatda oddiy matn chiqadi.
func Setup(level slog.Level, environment string) {
	options := &slog.HandlerOptions{Level: level}

	var handler slog.Handler
	if environment == "production" {
		handler = slog.NewJSONHandler(os.Stdout, options)
	} else {
		handler = slog.NewTextHandler(os.Stdout, options)
	}

	slog.SetDefault(slog.New(handler))
}
