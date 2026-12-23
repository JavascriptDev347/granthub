package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/JavascriptDev347/granthub.git/internal/domain"
	"github.com/JavascriptDev347/granthub.git/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type roleRepository struct {
	db DBExecutor
}

func NewRoleRepository(db DBExecutor) repository.RoleRepository {
	return &roleRepository{db: db}
}

func (repository *roleRepository) FindByName(ctx context.Context, roleName string) (*domain.Role, error) {
	const query = `SELECT id, name, title, description FROM shared.roles WHERE name = $1`

	rows, err := repository.db.Query(ctx, query, roleName)
	if err != nil {
		return nil, fmt.Errorf("roleRepository.FindByName query: %w", err)
	}

	role, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.Role])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("roleRepository.FindByName: %w", err)
	}

	return &role, nil

}

func (repository *roleRepository) FindByUserID(ctx context.Context, userID uuid.UUID) ([]domain.Role, error) {
	const query = `SELECT roles.id, roles.name, roles.title, roles.description FROM shared.roles AS roles
                   JOIN shared.user_roles on user_roles.role_id = roles.id WHERE user_roles.user_id = $1 ORDER BY roles.name`

	rows, err := repository.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("roleRepository.FindByUserID query: %w", err)
	}

	roles, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.Role])
	if err != nil {
		return nil, fmt.Errorf("roleRepository.FindByUserID: %w", err)
	}

	return roles, nil
}

func (repository *roleRepository) AssignToUser(ctx context.Context, userID uuid.UUID, roleName string) error {
	const query = `
			INSERT INTO shared.user_roles (user_id, role_id)
			SELECT $1, id FROM shared.roles WHERE name = $2
			ON CONFLICT DO NOTHING`

	if _, err := repository.db.Exec(ctx, query, userID, roleName); err != nil {
		return fmt.Errorf("roleRepository.AssignToUser: %w", err)
	}
	return nil
}

func (repository *roleRepository) RemoveFromUser(ctx context.Context, userID uuid.UUID, roleName string) error {
	const query = `
			DELETE FROM shared.user_roles
			WHERE user_id = $1
			  AND role_id = (SELECT id FROM shared.roles WHERE name = $2)`

	if _, err := repository.db.Exec(ctx, query, userID, roleName); err != nil {
		return fmt.Errorf("roleRepository.RemoveFromUser: %w", err)
	}
	return nil
}
