package service

import (
	"context"
	"fmt"

	"github.com/JavascriptDev347/granthub.git/internal/repository"
)

type AuthorizationService struct {
	permissions repository.PermissionRepository
}

func NewAuthorizationService(permissions repository.PermissionRepository) *AuthorizationService {
	return &AuthorizationService{permissions: permissions}
}

// HasPermission rolda resource.action ruxsati bor-yo'qligini aytadi.
func (s *AuthorizationService) HasPermission(ctx context.Context, roleName, resource, action string) (bool, error) {
	permissions, err := s.permissions.FindByRoleName(ctx, roleName)
	if err != nil {
		return false, fmt.Errorf("authorizationService.HasPermission: %w", err)
	}

	target := resource + "." + action
	for _, permission := range permissions {
		if permission.String() == target {
			return true, nil
		}
	}
	return false, nil
}
