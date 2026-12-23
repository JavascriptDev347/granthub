package postgres

import (
	"context"
	"fmt"

	"github.com/JavascriptDev347/granthub.git/internal/domain"
	"github.com/JavascriptDev347/granthub.git/internal/repository"
	"github.com/jackc/pgx/v5"
)

type permissionRepository struct {
	db DBExecutor
}

func NewPermissionRepository(db DBExecutor) repository.PermissionRepository {
	return &permissionRepository{db: db}
}

func (repository *permissionRepository) FindByRoleName(ctx context.Context, roleName string) ([]domain.Permission, error) {
	const query = `
			SELECT permissions.id, permissions.resource, permissions.action
			FROM shared.permissions
			JOIN shared.role_permissions ON role_permissions.permission_id = permissions.id
			JOIN shared.roles ON roles.id = role_permissions.role_id
			WHERE roles.name = $1
			ORDER BY permissions.resource, permissions.action`

	rows, err := repository.db.Query(ctx, query, roleName)
	if err != nil {
		return nil, fmt.Errorf("permissionRepository.FindByRoleName query: %w", err)
	}

	permissions, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.Permission])
	if err != nil {
		return nil, fmt.Errorf("permissionRepository.FindByRoleName: %w", err)
	}

	return permissions, nil
}
