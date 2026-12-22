package middleware

import (
	"github.com/JavascriptDev347/granthub.git/internal/i18n"
	"github.com/gofiber/fiber/v3"
)

type languageKey struct{}

// DetectLanguage so'rov tilini aniqlab, context'ga yozadi.
func DetectLanguage(translator *i18n.Translator) fiber.Handler {
	return func(c fiber.Ctx) error {
		c.Locals(languageKey{}, translator.Match(c.Get(fiber.HeaderAcceptLanguage)))
		return c.Next()
	}
}

// Language joriy so'rov tilini qaytaradi.
func Language(c fiber.Ctx) string {
	if lang, ok := c.Locals(languageKey{}).(string); ok {
		return lang
	}
	return i18n.DefaultLanguage
}
