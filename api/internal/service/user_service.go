package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"time"

	"github.com/JavascriptDev347/granthub.git/internal/cache"
	"github.com/JavascriptDev347/granthub.git/internal/domain"
	"github.com/JavascriptDev347/granthub.git/internal/email"
	"github.com/JavascriptDev347/granthub.git/internal/logging"
	"github.com/JavascriptDev347/granthub.git/internal/repository"
	"github.com/google/uuid"
)

const (
	otpTTL         = 5 * time.Minute
	otpMaxAttempts = 5
)

// PasswordHasher va OtpSender service'ga kerakli narsalar ro'yxati.
// Testda ularning o'rniga soxtasi beriladi.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(password, encoded string) (bool, error)
}

type OtpSender interface {
	SendOtp(ctx context.Context, data email.OtpData) error
}

type UserService struct {
	userRepository         repository.UserRepository
	roleRepository         repository.RoleRepository
	refreshTokenRepository repository.RefreshTokenRepository
	cache                  cache.Cache
	passwordHasher         PasswordHasher
	otpSender              OtpSender
}

func NewUserService(
	userRepository repository.UserRepository,
	roleRepository repository.RoleRepository,
	refreshTokenRepository repository.RefreshTokenRepository,
	cache cache.Cache,
	passwordHasher PasswordHasher,
	otpSender OtpSender,
) *UserService {
	return &UserService{
		userRepository:         userRepository,
		roleRepository:         roleRepository,
		refreshTokenRepository: refreshTokenRepository,
		cache:                  cache,
		passwordHasher:         passwordHasher,
		otpSender:              otpSender,
	}
}

// FindByID foydalanuvchini ID bo'yicha topadi.
func (service *UserService) FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	if id == uuid.Nil {
		return nil, domain.ErrValidation
	}

	user, err := service.userRepository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("userService.FindByID: %w", err)
	}
	return user, nil
}

// Register avval xatni yuboradi, keyin foydalanuvchini saqlaydi.
// Xat ketmasa bazada yarim ochilgan hisob qolmaydi va foydalanuvchi
// shu email bilan bemalol qayta urinadi.
func (service *UserService) Register(ctx context.Context, user *domain.User, password string) error {

	_, errorFindByEmail := service.userRepository.FindByEmail(ctx, user.Email)
	if errorFindByEmail == nil {
		return domain.NewError(domain.ErrConflict, "EMAIL_TAKEN")
	}

	if !errors.Is(errorFindByEmail, domain.ErrNotFound) {
		return fmt.Errorf("userService.Register: %w", errorFindByEmail)
	}

	passwordHash, errorPassHasher := service.passwordHasher.Hash(password)
	if errorPassHasher != nil {
		return fmt.Errorf("userService.Register password hasher: %w", errorPassHasher)
	}

	user.PasswordHash = passwordHash
	user.Status = domain.UserStatusPending
	if errorSendOtpEmail := service.sendOtpEmail(ctx, user); errorSendOtpEmail != nil {
		return fmt.Errorf("userService.Register sendOtpEmail: %w", errorSendOtpEmail)
	}

	if err := service.userRepository.Create(ctx, user); err != nil {
		return fmt.Errorf("userService.Register: %w", err)
	}

	slog.InfoContext(ctx, "foydalanuvchi ro'yxatdan o'tdi", "user_id", user.ID, "email", logging.MaskEmail(user.Email))

	return nil
}

// ActivateUser kodni tekshiradi va hisobni faollashtiradi.
func (service *UserService) ActivateUser(ctx context.Context, userEmail, otp string) (*domain.User, error) {
	if err := service.verifyOtp(ctx, userEmail, otp); err != nil {
		return nil, fmt.Errorf("userService.ActivateUser verifyOTP: %w", err)
	}

	if err := service.userRepository.ActivateUser(ctx, userEmail); err != nil {
		return nil, fmt.Errorf("userService.ActivateUser: %w", err)
	}

	user, err := service.userRepository.FindByEmail(ctx, userEmail)
	if err != nil {
		return nil, fmt.Errorf("userService.ActivateUser: %w", err)
	}

	return user, nil
}

// ResendOtp faqat hali tasdiqlanmagan hisobga yangi kod yuboradi.
func (service *UserService) ResendOtp(ctx context.Context, userEmail string) error {
	user, err := service.userRepository.FindByEmail(ctx, userEmail)
	if err != nil {
		return fmt.Errorf("userService.ResendOtp: %w", err)
	}
	if user.Status != domain.UserStatusPending {
		return domain.NewError(domain.ErrConflict, "USER_ALREADY_ACTIVE")
	}

	if err := service.sendOtpEmail(ctx, user); err != nil {
		return fmt.Errorf("userService.ResendOtp: %w", err)
	}
	return nil
}

func (service *UserService) sendOtpEmail(ctx context.Context, user *domain.User) error {
	otp, err := generateOtp()
	if err != nil {
		return err
	}
	// Redis'da kodning o'zi emas, hash'i turadi.
	otpHash, err := service.passwordHasher.Hash(otp)
	if err != nil {
		return err
	}

	// Yangi kod eski urinishlar sanog'ini ham tozalaydi.
	if err := service.cache.Delete(ctx, cache.OtpAttemptsByUserEmailKey(user.Email)); err != nil {
		return err
	}
	if err := service.cache.Set(ctx, cache.OtpByUserEmailKey(user.Email), otpHash, otpTTL); err != nil {
		return err
	}

	if err := service.otpSender.SendOtp(ctx, email.OtpData{
		Email:    user.Email,
		FullName: user.FullName,
		Language: user.Language,
		Otp:      otp,
		TTL:      otpTTL,
	}); err != nil {
		return err
	}

	// Kodning o'zi hech qachon logga yozilmaydi.
	slog.InfoContext(ctx, "otp yuborildi", "email", logging.MaskEmail(user.Email))
	return nil
}

func (service *UserService) verifyOtp(ctx context.Context, userEmail, otp string) error {
	otpKey := cache.OtpByUserEmailKey(userEmail)

	// Avval sanaymiz, keyin tekshiramiz. Teskari bo'lsa, bir vaqtda
	// yuborilgan yuzta so'rov hammasi "0 ta urinish"ni ko'rib o'tib ketadi.
	attempts, err := service.cache.Increment(ctx, cache.OtpAttemptsByUserEmailKey(userEmail), otpTTL)
	if err != nil {
		return err
	}
	if attempts > otpMaxAttempts {
		_ = service.cache.Delete(ctx, otpKey)
		return domain.NewError(domain.ErrValidation, "OTP_ATTEMPTS_EXCEEDED")
	}

	var otpHash string
	err = service.cache.Get(ctx, otpKey, &otpHash)
	if errors.Is(err, cache.ErrCacheMiss) {
		return domain.NewError(domain.ErrValidation, "OTP_INVALID")
	}
	if err != nil {
		return err
	}

	ok, err := service.passwordHasher.Verify(otp, otpHash)
	if err != nil {
		return err
	}
	if !ok {
		return domain.NewError(domain.ErrValidation, "OTP_INVALID")
	}

	// Kod bir martalik.
	return service.cache.Delete(ctx, otpKey, cache.OtpAttemptsByUserEmailKey(userEmail))

}

func (service *UserService) Update(ctx context.Context, user *domain.User) error {
	if _, err := service.userRepository.FindByID(ctx, user.ID); err != nil {
		return fmt.Errorf("userService.Update find by id: %w", err)
	}

	if err := service.userRepository.Update(ctx, user); err != nil {
		return fmt.Errorf("userService.Update: %w", err)
	}
	return nil
}

// List foydalanuvchilarning bitta sahifasini va umumiy sonini qaytaradi.
func (service *UserService) List(ctx context.Context, page, pageSize int, search string) ([]domain.User, int64, error) {
	users, total, err := service.userRepository.List(ctx, page, pageSize, search)
	if err != nil {
		return nil, 0, fmt.Errorf("userService.List: %w", err)
	}
	return users, total, nil
}

// ListRoles foydalanuvchining rollarini qaytaradi.
func (service *UserService) ListRoles(ctx context.Context, userID uuid.UUID) ([]domain.Role, error) {
	if _, err := service.userRepository.FindByID(ctx, userID); err != nil {
		return nil, fmt.Errorf("userService.ListRoles find user: %w", err)
	}

	roles, err := service.roleRepository.FindByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("userService.ListRoles: %w", err)
	}
	return roles, nil
}

// AddRole foydalanuvchiga rol beradi. Rol bor bo'lsa, hech narsa o'zgarmaydi.
func (service *UserService) AddRole(ctx context.Context, userID uuid.UUID, roleName string) error {
	if isBoardRole(roleName) {
		return domain.NewError(domain.ErrValidation, "ROLE_BOARD_ONLY")
	}

	if _, err := service.userRepository.FindByID(ctx, userID); err != nil {
		return fmt.Errorf("userService.AddRole find user: %w", err)
	}
	if _, err := service.roleRepository.FindByName(ctx, roleName); err != nil {
		return fmt.Errorf("userService.AddRole find role: %w", err)
	}

	if err := service.roleRepository.AssignToUser(ctx, userID, roleName); err != nil {
		return fmt.Errorf("userService.AddRole: %w", err)
	}
	return nil
}

// RemoveRole rolni olib tashlaydi va barcha sessiyalarni yopadi.
func (service *UserService) RemoveRole(ctx context.Context, userID uuid.UUID, roleName string) error {
	if isBoardRole(roleName) {
		return domain.NewError(domain.ErrValidation, "ROLE_BOARD_ONLY")
	}

	if _, err := service.userRepository.FindByID(ctx, userID); err != nil {
		return fmt.Errorf("userService.RemoveRole find user: %w", err)
	}

	if err := service.roleRepository.RemoveFromUser(ctx, userID, roleName); err != nil {
		return fmt.Errorf("userService.RemoveRole: %w", err)
	}
	if err := service.refreshTokenRepository.RevokeAllByUserID(ctx, userID); err != nil {
		return fmt.Errorf("userService.RemoveRole revoke: %w", err)
	}
	return nil
}

// isBoardRole rais va a'zo faqat komissiya endpointi orqali tayinlanadi.
func isBoardRole(roleName string) bool {
	return roleName == domain.RoleChairman || roleName == domain.RoleCommission
}

// generateOtp 000000 dan 999999 gacha tasodifiy kod yasaydi.
// math/rand emas, crypto/rand: natijani oldindan bilib bo'lmaydi.
func generateOtp() (string, error) {
	number, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", fmt.Errorf("generate otp: %w", err)
	}
	return fmt.Sprintf("%06d", number.Int64()), nil
}
