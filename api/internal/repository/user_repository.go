package repository

import (
	"context"

	"github.com/JavascriptDev347/granthub.git/internal/domain"
	"github.com/google/uuid"
)

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	Update(ctx context.Context, user *domain.User) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	ActivateUser(ctx context.Context, email string) error
	List(ctx context.Context, page, pageSize int, search string) ([]domain.User, int64, error)
}
