package repository

import (
	"context"

	"github.com/JavascriptDev347/granthub.git/internal/domain"
	"github.com/google/uuid"
)

type RoleRepository interface {
	FindByName(ctx context.Context, name string) (*domain.Role, error)
	FindByUserID(ctx context.Context, userID uuid.UUID) ([]domain.Role, error)
	AssignToUser(ctx context.Context, userID uuid.UUID, roleName string) error
	RemoveFromUser(ctx context.Context, userID uuid.UUID, roleName string) error
}
