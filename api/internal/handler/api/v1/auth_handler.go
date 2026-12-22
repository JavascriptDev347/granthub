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
}

func NewAuthHandler(userService *service.UserService) *AuthHandler {
	return &AuthHandler{userService: userService}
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
