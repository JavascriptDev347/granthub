package v1

import "github.com/gofiber/fiber/v3"

type normalizer interface {
	Normalize()
}

// bindBody tartibi: JSON'ni o'qish, tozalash, keyin tekshirish.
// Tozalash oldin bo'lmasa, " " dan iborat ism "required"dan o'tib ketadi.
func bindBody(c fiber.Ctx, request normalizer) error {
	if err := c.Bind().SkipValidation(true).Body(request); err != nil {
		return err
	}

	request.Normalize()

	return c.App().Config().StructValidator.Validate(request)
}

// bindQuery URL'dagi ?page=2&page_size=20 kabi qiymatlarni o'qiydi.
func bindQuery(c fiber.Ctx, request normalizer) error {
	if err := c.Bind().SkipValidation(true).Query(request); err != nil {
		return err
	}

	request.Normalize()

	return c.App().Config().StructValidator.Validate(request)
}
