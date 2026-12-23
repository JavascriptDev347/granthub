package v1

import (
	"github.com/JavascriptDev347/granthub.git/internal/domain"
	"github.com/JavascriptDev347/granthub.git/internal/dto/request"
	"github.com/JavascriptDev347/granthub.git/internal/dto/response"
	responsev1 "github.com/JavascriptDev347/granthub.git/internal/dto/response/v1"
	"github.com/JavascriptDev347/granthub.git/internal/middleware"
	"github.com/JavascriptDev347/granthub.git/internal/service"
	"github.com/gofiber/fiber/v3"
)

type AuthHandler struct {
	userService *service.UserService
	authService *service.AuthService
}

func NewAuthHandler(userService *service.UserService, authService *service.AuthService) *AuthHandler {
	return &AuthHandler{userService: userService, authService: authService}
}

// Register yangi foydalanuvchi yaratadi va emailiga kod yuboradi.
//
// @Summary      Ro'yxatdan o'tish
// @Description  Foydalanuvchi pending holatda yaratiladi, emailiga 6 xonali kod boradi.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        Accept-Language  header  string  false  "Javob tili"  Enums(uz, en, ru)  default(uz)
// @Param        body  body      request.CreateUserRequest  true  "Yangi foydalanuvchi"
// @Success      201   {object}  response.Success{data=v1.UserResponse}
// @Failure      400   {object}  response.Failure  "JSON buzuq"
// @Failure      409   {object}  response.Failure  "EMAIL_TAKEN"
// @Failure      422   {object}  response.Failure  "VALIDATION_FAILED"
// @Failure      500   {object}  response.Failure  "INTERNAL_ERROR"
// @Router       /auth/register [post]
func (h *AuthHandler) Register(c fiber.Ctx) error {
	var body request.CreateUserRequest
	if err := bindBody(c, &body); err != nil {
		return err
	}

	user := &domain.User{
		Email:    body.Email,
		FullName: body.FullName,
		Language: middleware.Language(c),
	}
	if err := h.userService.Register(c.Context(), user, body.Password); err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success{Data: responsev1.NewUserResponse(user)})
}

// Login foydalanuvchi login qilishi.
//
// @Summary      Login qilish
// @Description  Foydalanuvchi Login qilishi
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        Accept-Language  header  string  false  "Javob tili"  Enums(uz, en, ru)  default(uz)
// @Param        body  body      request.LoginUserRequest  true  "foydalanuvchi"
// @Success      200   {object}  response.Success{data=v1.TokenPairResponse}
// @Failure      400   {object}  response.Failure  "JSON buzuq"
// @Failure      422   {object}  response.Failure  "VALIDATION_FAILED"
// @Failure      500   {object}  response.Failure  "INTERNAL_ERROR"
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c fiber.Ctx) error {
	var body request.LoginUserRequest
	if err := bindBody(c, &body); err != nil {
		return err
	}

	tokenPair, errorLoginUser := h.authService.Login(c.Context(), body.Email, body.Password)
	if errorLoginUser != nil {
		return errorLoginUser
	}

	return c.Status(fiber.StatusOK).JSON(response.Success{Data: responsev1.TokenPairResponse{
		AccessToken:          tokenPair.AccessToken,
		RefreshToken:         tokenPair.RefreshToken,
		AccessTokenExpiresAt: tokenPair.AccessTokenExpiresAt,
	}})
}

// Refresh eski refresh tokenni yangi juftlikka almashtiradi.
//
// @Summary      Tokenni yangilash
// @Description  Eski refresh token bekor bo'ladi. U qayta yuborilsa, barcha sessiyalar yopiladi.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        Accept-Language  header  string  false  "Javob tili"  Enums(uz, en, ru)  default(uz)
// @Param        body  body      request.RefreshTokenRequest  true  "Refresh token"
// @Success      200   {object}  response.Success{data=v1.TokenPairResponse}
// @Failure      400   {object}  response.Failure  "JSON buzuq"
// @Failure      401   {object}  response.Failure  "UNAUTHORIZED"
// @Failure      403   {object}  response.Failure  "FORBIDDEN"
// @Failure      422   {object}  response.Failure  "VALIDATION_FAILED"
// @Failure      500   {object}  response.Failure  "INTERNAL_ERROR"
// @Router       /auth/refresh [post]
func (h *AuthHandler) Refresh(c fiber.Ctx) error {
	var body request.RefreshTokenRequest
	if err := bindBody(c, &body); err != nil {
		return err
	}

	tokenPair, err := h.authService.Refresh(c.Context(), body.RefreshToken)
	if err != nil {
		return err
	}

	return c.JSON(response.Success{Data: responsev1.TokenPairResponse{
		AccessToken:          tokenPair.AccessToken,
		RefreshToken:         tokenPair.RefreshToken,
		AccessTokenExpiresAt: tokenPair.AccessTokenExpiresAt,
	}})
}

// Logout refresh tokenni bekor qiladi.
//
// @Summary      Tizimdan chiqish
// @Description  Token topilmasa ham 204 qaytadi.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        Accept-Language  header  string  false  "Javob tili"  Enums(uz, en, ru)  default(uz)
// @Param        body  body  request.RefreshTokenRequest  true  "Refresh token"
// @Success      204   "Sessiya yopildi"
// @Failure      400   {object}  response.Failure  "JSON buzuq"
// @Failure      422   {object}  response.Failure  "VALIDATION_FAILED"
// @Failure      500   {object}  response.Failure  "INTERNAL_ERROR"
// @Router       /auth/logout [post]
func (h *AuthHandler) Logout(c fiber.Ctx) error {
	var body request.RefreshTokenRequest
	if err := bindBody(c, &body); err != nil {
		return err
	}

	if err := h.authService.Logout(c.Context(), body.RefreshToken); err != nil {
		return err
	}

	return c.SendStatus(fiber.StatusNoContent)
}
