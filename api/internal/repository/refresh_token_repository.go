package repository

import (
	"context"

	"github.com/JavascriptDev347/granthub.git/internal/domain"
	"github.com/google/uuid"
)

type RefreshTokenRepository interface {
	Create(ctx context.Context, token *domain.RefreshToken) error
	FindByTokenHash(ctx context.Context, tokenHash string) (*domain.RefreshToken, error)
	// RevokeByTokenHash token aynan shu chaqiruvda bekor bo'lsa true qaytaradi.
	RevokeByTokenHash(ctx context.Context, tokenHash string) (bool, error)
	RevokeAllByUserID(ctx context.Context, userID uuid.UUID) error
}
