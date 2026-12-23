package v1

import (
	"github.com/JavascriptDev347/granthub.git/internal/domain"
	"github.com/JavascriptDev347/granthub.git/internal/dto/request"
	"github.com/JavascriptDev347/granthub.git/internal/dto/response"
	responsev1 "github.com/JavascriptDev347/granthub.git/internal/dto/response/v1"
	"github.com/JavascriptDev347/granthub.git/internal/service"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// Activate emailga kelgan kod bilan hisobni faollashtiradi.
//
// @Summary      Emailni tasdiqlash
// @Description  Kod 5 daqiqa yashaydi, 5 ta urinish beriladi.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        Accept-Language  header  string  false  "Javob tili"  Enums(uz, en, ru)  default(uz)
// @Param        body  body      request.ActivateUserRequest  true  "Email va kod"
// @Success      200   {object}  response.Success{data=v1.UserResponse}
// @Failure      400   {object}  response.Failure  "JSON buzuq"
// @Failure      422   {object}  response.Failure  "OTP_INVALID, OTP_ATTEMPTS_EXCEEDED, VALIDATION_FAILED"
// @Failure      500   {object}  response.Failure  "INTERNAL_ERROR"
// @Router       /auth/activate [post]
func (h *UserHandler) Activate(c fiber.Ctx) error {
	var body request.ActivateUserRequest
	if err := bindBody(c, &body); err != nil {
		return err
	}

	user, err := h.userService.ActivateUser(c.Context(), body.Email, body.Otp)
	if err != nil {
		return err
	}

	return c.JSON(response.Success{Data: responsev1.NewUserResponse(user)})
}

// ResendOtp hali tasdiqlanmagan hisobga yangi kod yuboradi.
//
// @Summary      Kodni qayta yuborish
// @Description  Eski kod bekor bo'ladi, urinishlar sanog'i noldan boshlanadi.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        Accept-Language  header  string  false  "Javob tili"  Enums(uz, en, ru)  default(uz)
// @Param        body  body  request.ResendOtpRequest  true  "Email"
// @Success      204   "Kod yuborildi"
// @Failure      400   {object}  response.Failure  "JSON buzuq"
// @Failure      404   {object}  response.Failure  "USER_NOT_FOUND"
// @Failure      409   {object}  response.Failure  "USER_ALREADY_ACTIVE"
// @Failure      422   {object}  response.Failure  "VALIDATION_FAILED"
// @Failure      500   {object}  response.Failure  "INTERNAL_ERROR"
// @Router       /auth/resend-otp [post]
func (h *UserHandler) ResendOtp(c fiber.Ctx) error {
	var body request.ResendOtpRequest
	if err := bindBody(c, &body); err != nil {
		return err
	}

	if err := h.userService.ResendOtp(c.Context(), body.Email); err != nil {
		return err
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// Me token egasining profilini qaytaradi.
//
// @Summary      Mening profilim
// @Tags         Auth
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language  header  string  false  "Javob tili"  Enums(uz, en, ru)  default(uz)
// @Success      200   {object}  response.Success{data=v1.UserResponse}
// @Failure      401   {object}  response.Failure  "UNAUTHORIZED"
// @Failure      404   {object}  response.Failure  "USER_NOT_FOUND"
// @Failure      500   {object}  response.Failure  "INTERNAL_ERROR"
// @Router       /auth/me [get]
func (h *UserHandler) Me(c fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(uuid.UUID)
	if !ok {
		return domain.ErrUnauthorized
	}

	user, err := h.userService.FindByID(c.Context(), userID)
	if err != nil {
		return err
	}
	return c.JSON(response.Success{Data: responsev1.NewUserResponse(user)})
}

// Update token egasining profilini yangilaydi.
//
// @Summary      Profilni yangilash
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language  header  string  false  "Javob tili"  Enums(uz, en, ru)  default(uz)
// @Param        body  body      request.UpdateUserRequest  true  "Yangi ma'lumot"
// @Success      200   {object}  response.Success{data=v1.UserResponse}
// @Failure      400   {object}  response.Failure  "JSON buzuq"
// @Failure      401   {object}  response.Failure  "UNAUTHORIZED"
// @Failure      404   {object}  response.Failure  "USER_NOT_FOUND"
// @Failure      422   {object}  response.Failure  "VALIDATION_FAILED"
// @Failure      500   {object}  response.Failure  "INTERNAL_ERROR"
// @Router       /update/me [put]
func (h *UserHandler) Update(c fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(uuid.UUID)
	if !ok {
		return domain.ErrUnauthorized
	}

	var body request.UpdateUserRequest
	if err := bindBody(c, &body); err != nil {
		return err
	}

	user, err := h.userService.FindByID(c.Context(), userID)
	if err != nil {
		return err
	}

	user.FullName = body.FullName
	user.Language = body.Language
	if err := h.userService.Update(c.Context(), user); err != nil {
		return err
	}

	return c.JSON(response.Success{Data: responsev1.NewUserResponse(user)})
}
