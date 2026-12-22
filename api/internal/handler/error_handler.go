package handler

import (
	"errors"

	"github.com/JavascriptDev347/granthub.git/internal/domain"
	"github.com/JavascriptDev347/granthub.git/internal/dto/response"
	"github.com/JavascriptDev347/granthub.git/internal/i18n"
	"github.com/JavascriptDev347/granthub.git/internal/middleware"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

// NewErrorHandler loyihadagi har qanday xatoni HTTP javobga
// aylantiradigan yagona joy.
func NewErrorHandler(translator *i18n.Translator) fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {
		status, code := classify(err)
		lang := middleware.Language(c)

		fields := make(map[string]string)
		var domainErr *domain.Error
		if errors.As(err, &domainErr) {
			for _, field := range domainErr.Fields {
				fields[field.Field] = translator.Translate(lang, "validation."+field.Rule, field.Param)
			}
		}

		return c.Status(status).JSON(response.Failure{
			Error: response.Error{
				Code:    code,
				Message: translator.Translate(lang, code, ""),
				Fields:  fields,
			},
			RequestID: requestid.FromContext(c),
		})
	}
}

// classify xatoga mos HTTP kod va mijozga ko'rinadigan kodni topadi.
// Noma'lum xato doim 500: uning matni mijozga chiqmaydi, faqat logda qoladi.
func classify(err error) (status int, code string) {
	switch {
	case errors.Is(err, domain.ErrValidation):
		status, code = fiber.StatusUnprocessableEntity, "VALIDATION_FAILED"
	case errors.Is(err, domain.ErrUnauthorized):
		status, code = fiber.StatusUnauthorized, "UNAUTHORIZED"
	case errors.Is(err, domain.ErrForbidden):
		status, code = fiber.StatusForbidden, "FORBIDDEN"
	case errors.Is(err, domain.ErrNotFound):
		status, code = fiber.StatusNotFound, "NOT_FOUND"
	case errors.Is(err, domain.ErrConflict):
		status, code = fiber.StatusConflict, "CONFLICT"
	default:
		return classifyFiber(err)
	}

	// Aniqroq kod berilgan bo'lsa (USER_NOT_FOUND), umumiysi o'rniga shu chiqadi.
	var domainErr *domain.Error
	if errors.As(err, &domainErr) {
		code = domainErr.Code
	}

	return status, code
}

// classifyFiber Fiber'ning o'zidan chiqqan xatolar uchun:
// yo'q manzil, noto'g'ri metod, buzuq JSON.
func classifyFiber(err error) (status int, code string) {
	var bindErr *fiber.BindError
	if errors.As(err, &bindErr) {
		return fiber.StatusBadRequest, "BAD_REQUEST"
	}

	var fiberErr *fiber.Error
	if !errors.As(err, &fiberErr) || fiberErr.Code < 400 || fiberErr.Code >= 500 {
		return fiber.StatusInternalServerError, "INTERNAL_ERROR"
	}

	switch fiberErr.Code {
	case fiber.StatusNotFound:
		return fiberErr.Code, "ROUTE_NOT_FOUND"
	case fiber.StatusMethodNotAllowed:
		return fiberErr.Code, "METHOD_NOT_ALLOWED"
	case fiber.StatusRequestEntityTooLarge:
		return fiberErr.Code, "BODY_TOO_LARGE"
	default:
		return fiberErr.Code, "BAD_REQUEST"
	}
}
