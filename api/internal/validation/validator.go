package validation

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/JavascriptDev347/granthub.git/internal/domain"
	"github.com/go-playground/validator/v10"
)

// Validator fiber.StructValidator interfeysini bajaradi, shuning uchun
// c.Bind().Body(&request) o'qishdan keyin tekshiruvni o'zi chaqiradi.
type Validator struct {
	validate *validator.Validate
}

func New() *Validator {
	validate := validator.New(validator.WithRequiredStructEnabled())

	// Javobda Go nomi (FullName) emas, JSON nomi (full_name) chiqsin.
	validate.RegisterTagNameFunc(func(field reflect.StructField) string {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "" || name == "-" {
			return field.Name
		}
		return name
	})

	return &Validator{validate: validate}
}

func (v *Validator) Validate(out any) error {
	err := v.validate.Struct(out)
	if err == nil {
		return nil
	}

	var failures validator.ValidationErrors
	if !errors.As(err, &failures) {
		return fmt.Errorf("validate: %w", err)
	}

	result := domain.NewError(domain.ErrValidation, "VALIDATION_FAILED")
	for _, failure := range failures {
		// Namespace "RegisterRequest.address.city" ko'rinishida keladi.
		_, field, _ := strings.Cut(failure.Namespace(), ".")

		result.Fields = append(result.Fields, domain.FieldError{
			Field: field,
			Rule:  ruleName(failure),
			Param: failure.Param(),
		})
	}

	return result
}

// ruleName matn uchun min/max ni alohida nomlaydi:
// "kamida 8 ta belgi" va "kamida 8" boshqa-boshqa xabar.
func ruleName(failure validator.FieldError) string {
	switch tag := failure.Tag(); tag {
	case "min", "max":
		if failure.Kind() == reflect.String {
			return tag + "_length"
		}
		return tag
	case "required", "email", "len", "oneof":
		return tag
	default:
		return "invalid"
	}
}
