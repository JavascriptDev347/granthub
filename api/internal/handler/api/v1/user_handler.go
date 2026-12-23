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

// List foydalanuvchilar ro'yxatini qaytaradi.
//
// @Summary      Foydalanuvchilar ro'yxati
// @Description  Ruxsat: users.manage
// @Tags         Users
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language  header  string  false  "Javob tili"  Enums(uz, en, ru)  default(uz)
// @Param        page       query  int     false  "Sahifa"           default(1)
// @Param        page_size  query  int     false  "Sahifadagi soni"  default(20)
// @Param        search     query  string  false  "Ism yoki email"
// @Success      200   {object}  response.Success{data=[]v1.UserResponse}
// @Failure      401   {object}  response.Failure  "UNAUTHORIZED"
// @Failure      403   {object}  response.Failure  "FORBIDDEN"
// @Failure      422   {object}  response.Failure  "VALIDATION_FAILED"
// @Failure      500   {object}  response.Failure  "INTERNAL_ERROR"
// @Router       /users [get]
func (h *UserHandler) List(c fiber.Ctx) error {
	var query request.ListUsersRequest
	if err := bindQuery(c, &query); err != nil {
		return err
	}

	users, total, err := h.userService.List(c.Context(), query.Page, query.PageSize, query.Search)
	if err != nil {
		return err
	}

	return c.JSON(response.Success{
		Data: responsev1.NewUserListResponse(users),
		Meta: &response.Meta{Page: query.Page, PageSize: query.PageSize, Total: total},
	})
}

// FindByID bitta foydalanuvchini qaytaradi.
//
// @Summary      Foydalanuvchini ko'rish
// @Description  Ruxsat: users.manage
// @Tags         Users
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language  header  string  false  "Javob tili"  Enums(uz, en, ru)  default(uz)
// @Param        id    path      string  true  "Foydalanuvchi ID"
// @Success      200   {object}  response.Success{data=v1.UserResponse}
// @Failure      400   {object}  response.Failure  "ID noto'g'ri"
// @Failure      401   {object}  response.Failure  "UNAUTHORIZED"
// @Failure      403   {object}  response.Failure  "FORBIDDEN"
// @Failure      404   {object}  response.Failure  "USER_NOT_FOUND"
// @Failure      500   {object}  response.Failure  "INTERNAL_ERROR"
// @Router       /users/{id} [get]
func (h *UserHandler) FindByID(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.ErrBadRequest
	}

	user, err := h.userService.FindByID(c.Context(), id)
	if err != nil {
		return err
	}

	return c.JSON(response.Success{Data: responsev1.NewUserResponse(user)})
}

// ListRoles foydalanuvchining rollarini qaytaradi.
//
// @Summary      Foydalanuvchi rollari
// @Description  Ruxsat: users.manage
// @Tags         Users
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      string  true  "Foydalanuvchi ID"
// @Success      200   {object}  response.Success{data=[]v1.RoleResponse}
// @Failure      400   {object}  response.Failure  "ID noto'g'ri"
// @Failure      401   {object}  response.Failure  "UNAUTHORIZED"
// @Failure      403   {object}  response.Failure  "FORBIDDEN"
// @Failure      404   {object}  response.Failure  "USER_NOT_FOUND"
// @Router       /users/{id}/roles [get]
func (h *UserHandler) ListRoles(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.ErrBadRequest
	}

	roles, err := h.userService.ListRoles(c.Context(), id)
	if err != nil {
		return err
	}

	return c.JSON(response.Success{Data: responsev1.NewRoleListResponse(roles)})
}

// AddRole foydalanuvchiga rol beradi va yangi ro'yxatni qaytaradi.
//
// @Summary      Rol berish
// @Description  Ruxsat: users.manage. chairman va commission bu yerdan berilmaydi.
// @Tags         Users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      string                     true  "Foydalanuvchi ID"
// @Param        body  body      request.AssignRoleRequest  true  "Rol"
// @Success      200   {object}  response.Success{data=[]v1.RoleResponse}
// @Failure      400   {object}  response.Failure  "ID noto'g'ri yoki JSON buzuq"
// @Failure      401   {object}  response.Failure  "UNAUTHORIZED"
// @Failure      403   {object}  response.Failure  "FORBIDDEN"
// @Failure      404   {object}  response.Failure  "USER_NOT_FOUND, ROLE_NOT_FOUND"
// @Failure      422   {object}  response.Failure  "VALIDATION_FAILED, ROLE_BOARD_ONLY"
// @Router       /users/{id}/roles [post]
func (h *UserHandler) AddRole(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.ErrBadRequest
	}

	var body request.AssignRoleRequest
	if err := bindBody(c, &body); err != nil {
		return err
	}

	if err := h.userService.AddRole(c.Context(), id, body.RoleName); err != nil {
		return err
	}

	roles, err := h.userService.ListRoles(c.Context(), id)
	if err != nil {
		return err
	}

	return c.JSON(response.Success{Data: responsev1.NewRoleListResponse(roles)})
}

// RemoveRole foydalanuvchidan rolni olib tashlaydi.
//
// @Summary      Rolni olib tashlash
// @Description  Ruxsat: users.manage. Foydalanuvchining barcha sessiyalari yopiladi.
// @Tags         Users
// @Produce      json
// @Security     BearerAuth
// @Param        id         path  string  true  "Foydalanuvchi ID"
// @Param        role_name  path  string  true  "Rol nomi"
// @Success      204   "Rol olib tashlandi"
// @Failure      400   {object}  response.Failure  "ID noto'g'ri"
// @Failure      401   {object}  response.Failure  "UNAUTHORIZED"
// @Failure      403   {object}  response.Failure  "FORBIDDEN"
// @Failure      404   {object}  response.Failure  "USER_NOT_FOUND"
// @Failure      422   {object}  response.Failure  "ROLE_BOARD_ONLY"
// @Router       /users/{id}/roles/{role_name} [delete]
func (h *UserHandler) RemoveRole(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.ErrBadRequest
	}

	if err := h.userService.RemoveRole(c.Context(), id, c.Params("role_name")); err != nil {
		return err
	}

	return c.SendStatus(fiber.StatusNoContent)
}
