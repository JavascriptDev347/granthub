package router

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JavascriptDev347/granthub.git/internal/domain"
	"github.com/JavascriptDev347/granthub.git/internal/dto/response"
	"github.com/JavascriptDev347/granthub.git/internal/i18n"
	"github.com/JavascriptDev347/granthub.git/package/health"
	"github.com/gofiber/fiber/v3"
)

type testRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"min=8"`
	Age      int    `json:"age" validate:"min=18"`
}

// newTestApp haqiqiy router'ga faqat test uchun route qo'shadi.
func newTestApp(t *testing.T) *fiber.App {
	t.Helper()

	translator, err := i18n.NewTranslator()
	if err != nil {
		t.Fatalf("translator: %v", err)
	}

	app := New(Dependencies{Health: health.NewHandler(), Translator: translator})

	app.Post("/test/validate", func(c fiber.Ctx) error {
		var request testRequest
		if err := c.Bind().Body(&request); err != nil {
			return err
		}
		return c.JSON(response.Success{Data: request})
	})
	app.Get("/test/not-found", func(fiber.Ctx) error {
		return fmt.Errorf("service: %w", domain.ErrNotFound)
	})
	app.Get("/test/custom", func(fiber.Ctx) error {
		return fmt.Errorf("service: %w", domain.NewError(domain.ErrConflict, "EMAIL_TAKEN"))
	})
	app.Get("/test/internal", func(fiber.Ctx) error {
		return errors.New("maxfiy: baza paroli")
	})
	app.Get("/test/panic", func(fiber.Ctx) error {
		panic("maxfiy: panic matni")
	})

	return app
}

func send(t *testing.T, app *fiber.App, method, path, lang, body string) (int, response.Failure) {
	t.Helper()

	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept-Language", lang)

	result, err := app.Test(request)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer result.Body.Close()

	var failure response.Failure
	if err := json.NewDecoder(result.Body).Decode(&failure); err != nil {
		t.Fatalf("javob JSON emas: %v", err)
	}
	if id := result.Header.Get("X-Request-ID"); id == "" || (failure.RequestID != "" && failure.RequestID != id) {
		t.Errorf("request_id mos emas: header %q, body %q", id, failure.RequestID)
	}

	return result.StatusCode, failure
}

func TestErrors(t *testing.T) {
	app := newTestApp(t)

	tests := []struct {
		name, method, path, body string
		status                   int
		code                     string
	}{
		{"yo'q manzil", http.MethodGet, "/yoq", "", 404, "ROUTE_NOT_FOUND"},
		{"noto'g'ri metod", http.MethodPost, "/health/live", "", 405, "METHOD_NOT_ALLOWED"},
		{"oddiy domain xatosi", http.MethodGet, "/test/not-found", "", 404, "NOT_FOUND"},
		{"aniq kodli xato", http.MethodGet, "/test/custom", "", 409, "EMAIL_TAKEN"},
		{"buzuq json", http.MethodPost, "/test/validate", `{"email":`, 400, "BAD_REQUEST"},
		{"noto'g'ri tur", http.MethodPost, "/test/validate", `{"age":"o'n"}`, 400, "BAD_REQUEST"},
		{"validatsiya", http.MethodPost, "/test/validate", `{}`, 422, "VALIDATION_FAILED"},
		{"ichki xato", http.MethodGet, "/test/internal", "", 500, "INTERNAL_ERROR"},
		{"panic", http.MethodGet, "/test/panic", "", 500, "INTERNAL_ERROR"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			status, failure := send(t, app, test.method, test.path, "uz", test.body)

			if status != test.status || failure.Error.Code != test.code {
				t.Errorf("%d %s, kutilgan %d %s", status, failure.Error.Code, test.status, test.code)
			}
			if failure.RequestID == "" {
				t.Error("request_id bo'sh")
			}
			if strings.Contains(failure.Error.Message, "maxfiy") {
				t.Error("ichki xato matni mijozga chiqib ketdi")
			}
		})
	}
}

func TestSameCodeInThreeLanguages(t *testing.T) {
	app := newTestApp(t)

	messages := make(map[string]bool)
	for _, lang := range i18n.Languages {
		_, failure := send(t, app, http.MethodGet, "/yoq", lang, "")

		if failure.Error.Code != "ROUTE_NOT_FOUND" {
			t.Errorf("%s: kod o'zgardi: %s", lang, failure.Error.Code)
		}
		messages[failure.Error.Message] = true
	}

	if len(messages) != len(i18n.Languages) {
		t.Errorf("har tilda boshqa matn kutilgan: %v", messages)
	}
}

func TestValidationFields(t *testing.T) {
	app := newTestApp(t)

	_, failure := send(t, app, http.MethodPost, "/test/validate", "en", `{"email":"ali","password":"123","age":5}`)

	want := map[string]string{
		"email":    "Must be a valid email address",
		"password": "Must be at least 8 characters long",
		"age":      "Must be at least 18",
	}
	for field, message := range want {
		if failure.Error.Fields[field] != message {
			t.Errorf("%s: %q, kutilgan %q", field, failure.Error.Fields[field], message)
		}
	}
}
