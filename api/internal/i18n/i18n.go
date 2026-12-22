package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"strings"

	"golang.org/x/text/language"
)

const DefaultLanguage = "uz"

// Languages qo'llab-quvvatlanadigan tillar. Birinchisi standart til.
var Languages = []string{DefaultLanguage, "en", "ru"}

//go:embed locales/*.json
var localeFiles embed.FS

type Translator struct {
	messages map[string]map[string]string
	matcher  language.Matcher
}

func NewTranslator() (*Translator, error) {
	messages := make(map[string]map[string]string, len(Languages))
	tags := make([]language.Tag, 0, len(Languages))

	for _, lang := range Languages {
		data, err := localeFiles.ReadFile("locales/" + lang + ".json")
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", lang, err)
		}

		var catalog map[string]string
		if err := json.Unmarshal(data, &catalog); err != nil {
			return nil, fmt.Errorf("parse %s: %w", lang, err)
		}

		messages[lang] = catalog
		tags = append(tags, language.Make(lang))
	}

	return &Translator{messages: messages, matcher: language.NewMatcher(tags)}, nil
}

// Match Accept-Language qiymatiga eng mos tilni tanlaydi.
// "en-US" uchun "en", noma'lum til uchun "uz" qaytadi.
func (t *Translator) Match(acceptLanguage string) string {
	tags, _, err := language.ParseAcceptLanguage(acceptLanguage)
	if err != nil || len(tags) == 0 {
		return DefaultLanguage
	}

	_, index, _ := t.matcher.Match(tags...)
	return Languages[index]
}

// Translate kalit matnini qaytaradi va {param} o'rniga qiymat qo'yadi.
// Tarjima bo'lmasa "uz" matni, u ham bo'lmasa kalitning o'zi qaytadi.
func (t *Translator) Translate(lang, key, param string) string {
	message, ok := t.messages[lang][key]
	if !ok {
		message, ok = t.messages[DefaultLanguage][key]
	}
	if !ok {
		return key
	}

	return strings.ReplaceAll(message, "{param}", param)
}
