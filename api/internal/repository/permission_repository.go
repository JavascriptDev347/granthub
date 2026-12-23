package repository

import (
	"context"

	"github.com/JavascriptDev347/granthub.git/internal/domain"
)

type PermissionRepository interface {
	FindByRoleName(ctx context.Context, roleName string) ([]domain.Permission, error)
}
