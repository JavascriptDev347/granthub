package i18n

import "testing"

func newTranslator(t *testing.T) *Translator {
	t.Helper()

	translator, err := NewTranslator()
	if err != nil {
		t.Fatalf("NewTranslator: %v", err)
	}
	return translator
}

func TestAllLanguagesHaveSameKeys(t *testing.T) {
	translator := newTranslator(t)

	for _, from := range Languages {
		for _, to := range Languages {
			for key := range translator.messages[from] {
				if translator.messages[to][key] == "" {
					t.Errorf("%q kaliti %s.json da bor, %s.json da yo'q", key, from, to)
				}
			}
		}
	}
}

func TestMatch(t *testing.T) {
	translator := newTranslator(t)

	tests := map[string]string{
		"":                        "uz",
		"ru":                      "ru",
		"en-US":                   "en",
		"en-US,en;q=0.9,ru;q=0.8": "en",
		"en;q=0.3,ru;q=0.9":       "ru",
		"ja":                      "uz",
		"!!!":                     "uz",
	}

	for header, want := range tests {
		if got := translator.Match(header); got != want {
			t.Errorf("Match(%q) = %q, kutilgan %q", header, got, want)
		}
	}
}

func TestTranslate(t *testing.T) {
	translator := newTranslator(t)

	if got := translator.Translate("en", "validation.min_length", "8"); got != "Must be at least 8 characters long" {
		t.Errorf("param qo'yilmadi: %q", got)
	}
	if got := translator.Translate("en", "YOQ_KALIT", ""); got != "YOQ_KALIT" {
		t.Errorf("noma'lum kalit: %q", got)
	}
}
