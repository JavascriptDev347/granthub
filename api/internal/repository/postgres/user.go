package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/JavascriptDev347/granthub.git/internal/domain"
	"github.com/JavascriptDev347/granthub.git/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	userColumns = `id, email, password_hash, full_name, language, status, created_at, updated_at`

	uniqueViolation  = "23505" // PostgreSQL xato kodi
	usersEmailUnique = "users_email_key"
)

// likeEscaper qidiruv matnidagi % va _ ni oddiy belgiga aylantiradi.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

type userRepository struct {
	db DBExecutor
}

func NewUserRepository(db DBExecutor) repository.UserRepository {
	return &userRepository{db: db}
}

func (repository *userRepository) List(ctx context.Context, page, pageSize int, search string) ([]domain.User, int64, error) {
	const filter = `
			FROM shared.users
			WHERE deleted_at IS NULL
			  AND ($1::text IS NULL OR full_name ILIKE $1 OR email ILIKE $1)`
	const listQuery = `SELECT ` + userColumns + filter + `
			ORDER BY created_at DESC, id DESC
			LIMIT $2 OFFSET $3`
	const countQuery = `SELECT count(*)` + filter

	// nil bo'lsa SQL'da NULL bo'ladi va filtr o'chadi.
	var pattern *string
	if search != "" {
		value := "%" + likeEscaper.Replace(search) + "%"
		pattern = &value
	}

	rows, err := repository.db.Query(ctx, listQuery, pattern, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("userRepository.List query: %w", err)
	}
	users, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.User])
	if err != nil {
		return nil, 0, fmt.Errorf("userRepository.List: %w", err)
	}

	var total int64
	if err := repository.db.QueryRow(ctx, countQuery, pattern).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("userRepository.List count: %w", err)
	}
	return users, total, nil
}

func (repository *userRepository) Create(ctx context.Context, user *domain.User) error {
	const query = `INSERT INTO shared.users (id, email, password_hash, full_name, language, status)
	VALUES ($1,$2,$3,$4,$5,$6) RETURNING created_at, updated_at`
	id, err := uuid.NewV7()
	if err != nil {
		return fmt.Errorf("userRepository.Create: uuid: %w", err)
	}

	err = repository.db.QueryRow(ctx, query,
		id, user.Email, user.PasswordHash, user.FullName, user.Language, user.Status,
	).Scan(&user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation && pgErr.ConstraintName == usersEmailUnique {
			return domain.NewError(domain.ErrConflict, "EMAIL_TAKEN")
		}
		return fmt.Errorf("userRepository.Create: %w", err)
	}

	user.ID = id
	return nil
}

func (repository *userRepository) Update(ctx context.Context, user *domain.User) error {
	const query = `UPDATE shared.users SET full_name=$2, language =$3, updated_at=now() 
	WHERE id = $1 and deleted_at IS NULL`

	tag, err := repository.db.Exec(ctx, query, user.ID, user.FullName, user.Language)
	if err != nil {
		return fmt.Errorf("userRepository.Update: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.NewError(domain.ErrNotFound, "USER_NOT_FOUND")
	}

	return nil
}

func (repository *userRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	const query = `SELECT ` + userColumns + ` FROM shared.users WHERE id = $1 and deleted_at IS NULL`
	return repository.findOne(ctx, query, id)
}

func (repository *userRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	const query = `SELECT ` + userColumns + ` FROM shared.users WHERE email = $1 and deleted_at IS NULL`
	return repository.findOne(ctx, query, email)
}

func (repository *userRepository) ActivateUser(ctx context.Context, email string) error {
	const query = `
			UPDATE shared.users
			SET status = 'active', updated_at = now()
			WHERE email = $1 AND status = 'pending' AND deleted_at IS NULL`

	tag, err := repository.db.Exec(ctx, query, email)
	if err != nil {
		return fmt.Errorf("user.ActivateUser: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.NewError(domain.ErrNotFound, "USER_NOT_FOUND")
	}

	return nil
}

func (repository *userRepository) findOne(ctx context.Context, query string, arg any) (*domain.User, error) {
	rows, err := repository.db.Query(ctx, query, arg)
	if err != nil {
		return nil, fmt.Errorf("userRepository.findOne: %w", err)
	}

	// password_hash ustuni PasswordHash maydoniga nomi bo'yicha tushadi.
	user, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[domain.User])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.NewError(domain.ErrNotFound, "USER_NOT_FOUND")
	}
	if err != nil {
		return nil, fmt.Errorf("userRepository.findOne: %w", err)
	}

	return user, nil
}
