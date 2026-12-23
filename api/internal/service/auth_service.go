package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/JavascriptDev347/granthub.git/internal/domain"
	"github.com/JavascriptDev347/granthub.git/internal/repository"
	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
)

const refreshTokenRawBytes = 32

// rolePriority tartibi muhim: kuchliroq rol oldinda turadi.
var rolePriority = []string{
	domain.RoleAdmin,
	domain.RoleChairman,
	domain.RoleCommission,
	domain.RoleApplicant,
}

type AccessTokenClaims struct {
	UserID   uuid.UUID `json:"user_id"`
	RoleName string    `json:"role_name"`
	jwt.RegisteredClaims
}

type TokenPair struct {
	AccessToken          string
	RefreshToken         string
	AccessTokenExpiresAt time.Time
}

type AuthService struct {
	users                repository.UserRepository
	roles                repository.RoleRepository
	refreshTokens        repository.RefreshTokenRepository
	hasher               PasswordHasher
	jwtSecret            []byte
	accessTokenDuration  time.Duration
	refreshTokenDuration time.Duration
	dummyPasswordHash    string
}

func NewAuthService(
	users repository.UserRepository,
	refreshTokens repository.RefreshTokenRepository,
	hasher PasswordHasher,
	roles repository.RoleRepository,
	jwtSecret string,
	accessTokenDuration time.Duration,
	refreshTokenDuration time.Duration,
) (*AuthService, error) {
	dummyPasswordHash, err := hasher.Hash("timing-equalization-placeholder")
	if err != nil {
		return nil, fmt.Errorf("NewAuthService dummy hash: %w", err)
	}
	return &AuthService{
		users:                users,
		refreshTokens:        refreshTokens,
		hasher:               hasher,
		roles:                roles,
		jwtSecret:            []byte(jwtSecret),
		accessTokenDuration:  accessTokenDuration,
		refreshTokenDuration: refreshTokenDuration,
		dummyPasswordHash:    dummyPasswordHash,
	}, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*TokenPair, error) {
	email = strings.TrimSpace(email)
	if email == "" || password == "" {
		return nil, domain.ErrValidation
	}

	user, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			// Email yo'q bo'lsa ham hash hisoblanadi: javob vaqti bir xil chiqadi.
			_, _ = s.hasher.Verify(password, s.dummyPasswordHash)
			return nil, domain.ErrUnauthorized
		}
		return nil, fmt.Errorf("authService.Login find user: %w", err)
	}

	ok, err := s.hasher.Verify(password, user.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("authService.Login verify: %w", err)
	}
	if !ok {
		return nil, domain.ErrUnauthorized
	}
	if !user.IsActive() {
		return nil, domain.ErrForbidden
	}

	roleName, err := s.resolveRole(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("authService.Login: %w", err)
	}

	return s.IssueTokenPair(ctx, user.ID, roleName)
}

func (s *AuthService) Refresh(ctx context.Context, rawToken string) (*TokenPair, error) {
	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" {
		return nil, domain.ErrValidation
	}
	tokenHash := hashToken(rawToken)

	stored, err := s.refreshTokens.FindByTokenHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrUnauthorized
		}
		return nil, fmt.Errorf("authService.Refresh find: %w", err)
	}

	// Ishlatilgan token qayta keldi: o'g'irlangan bo'lishi mumkin.
	if stored.IsRevoked() {
		if err := s.refreshTokens.RevokeAllByUserID(ctx, stored.UserID); err != nil {
			return nil, fmt.Errorf("authService.Refresh revoke all: %w", err)
		}
		return nil, domain.ErrUnauthorized
	}

	user, err := s.users.FindByID(ctx, stored.UserID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrUnauthorized
		}
		return nil, fmt.Errorf("authService.Refresh find user: %w", err)
	}
	if !user.IsActive() {
		return nil, domain.ErrForbidden
	}

	if stored.IsExpired() {
		return nil, domain.ErrUnauthorized
	}

	// Rol bazadan qayta o'qiladi: admin uni o'zgartirgan bo'lishi mumkin.
	roleName, err := s.resolveRole(ctx, stored.UserID)
	if err != nil {
		return nil, fmt.Errorf("authService.Refresh: %w", err)
	}

	revoked, err := s.refreshTokens.RevokeByTokenHash(ctx, tokenHash)
	if err != nil {
		return nil, fmt.Errorf("authService.Refresh revoke: %w", err)
	}
	// Parallel so'rov bu tokenni bizdan oldin ishlatib bo'ldi.
	if !revoked {
		return nil, domain.ErrUnauthorized
	}

	return s.IssueTokenPair(ctx, stored.UserID, roleName)
}

func (s *AuthService) Logout(ctx context.Context, rawToken string) error {
	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" {
		return domain.ErrValidation
	}
	if _, err := s.refreshTokens.RevokeByTokenHash(ctx, hashToken(rawToken)); err != nil {
		return fmt.Errorf("authService.Logout: %w", err)
	}
	return nil
}

func (s *AuthService) ValidateAccessToken(tokenString string) (*AccessTokenClaims, error) {
	// tokenni ochadi va imzo vamuddatini o'zi tekshiradi

	parsedToken, errorParseToken := jwt.ParseWithClaims(tokenString, &AccessTokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, isHMAC := token.Method.(*jwt.SigningMethodHMAC); !isHMAC {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return s.jwtSecret, nil
	})

	if errorParseToken != nil {
		return nil, fmt.Errorf("authService.ValidateAccessToken: %w", errorParseToken)
	}

	claims, ok := parsedToken.Claims.(*AccessTokenClaims)
	if !ok || !parsedToken.Valid {
		return nil, errors.New("authService.ValidateAccessToken: invalid token claims")
	}

	return claims, nil
}

func (s *AuthService) IssueTokenPair(ctx context.Context, userID uuid.UUID, roleName string) (*TokenPair, error) {
	now := time.Now().UTC()

	accessToken, expiresAt, err := s.issueAccessToken(userID, roleName, now)
	if err != nil {
		return nil, err
	}

	rawToken, err := generateSecureToken()
	if err != nil {
		return nil, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("authService.IssueTokenPair uuid: %w", err)
	}

	if err := s.refreshTokens.Create(ctx, &domain.RefreshToken{
		ID:        id,
		UserID:    userID,
		TokenHash: hashToken(rawToken),
		ExpiresAt: now.Add(s.refreshTokenDuration),
		CreatedAt: now,
	}); err != nil {
		return nil, fmt.Errorf("authService.IssueTokenPair create: %w", err)
	}

	return &TokenPair{
		AccessToken:          accessToken,
		RefreshToken:         rawToken,
		AccessTokenExpiresAt: expiresAt,
	}, nil
}

func (s *AuthService) issueAccessToken(userID uuid.UUID, roleName string, now time.Time) (string, time.Time, error) {
	expiresAt := now.Add(s.accessTokenDuration)
	claims := AccessTokenClaims{
		UserID:   userID,
		RoleName: roleName,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.jwtSecret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("authService.issueAccessToken: %w", err)
	}
	return signed, expiresAt, nil
}

func generateSecureToken() (string, error) {
	b := make([]byte, refreshTokenRawBytes)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generateSecureToken: %w", err)
	}
	return hex.EncodeToString(b), nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// resolveRole tokenga yoziladigan rolni tanlaydi. Foydalanuvchida bir
// nechta rol bo'lsa, rolePriority ro'yxatida oldin turgani olinadi.
func (s *AuthService) resolveRole(ctx context.Context, userID uuid.UUID) (string, error) {
	roles, err := s.roles.FindByUserID(ctx, userID)
	if err != nil {
		return "", fmt.Errorf("resolveRole: %w", err)
	}

	for _, name := range rolePriority {
		for _, role := range roles {
			if role.Name == name {
				return role.Name, nil
			}
		}
	}

	return "", domain.ErrForbidden
}
