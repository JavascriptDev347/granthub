package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/JavascriptDev347/granthub.git/internal/domain"
	"github.com/JavascriptDev347/granthub.git/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type refreshTokenRepository struct {
	pool *pgxpool.Pool
}

func NewRefreshTokenRepository(pool *pgxpool.Pool) repository.RefreshTokenRepository {
	return &refreshTokenRepository{pool: pool}
}

func (r *refreshTokenRepository) Create(ctx context.Context, token *domain.RefreshToken) error {
	const query = `
		INSERT INTO app.refresh_tokens (id, user_id, token_hash, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5)`
	if _, err := r.pool.Exec(ctx, query,
		token.ID, token.UserID, token.TokenHash, token.ExpiresAt, token.CreatedAt,
	); err != nil {
		return fmt.Errorf("refreshTokenRepository.Create: %w", err)
	}
	return nil
}

func (r *refreshTokenRepository) FindByTokenHash(ctx context.Context, tokenHash string) (*domain.RefreshToken, error) {
	const query = `
		SELECT id, user_id, token_hash, expires_at, revoked_at, created_at
		FROM app.refresh_tokens WHERE token_hash = $1`
	rows, err := r.pool.Query(ctx, query, tokenHash)
	if err != nil {
		return nil, fmt.Errorf("refreshTokenRepository.FindByTokenHash query: %w", err)
	}
	token, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.RefreshToken])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("refreshTokenRepository.FindByTokenHash collect: %w", err)
	}
	return &token, nil
}

func (r *refreshTokenRepository) RevokeByTokenHash(ctx context.Context, tokenHash string) (bool, error) {
	const query = `
		UPDATE app.refresh_tokens SET revoked_at = now()
		WHERE token_hash = $1 AND revoked_at IS NULL`
	tag, err := r.pool.Exec(ctx, query, tokenHash)
	if err != nil {
		return false, fmt.Errorf("refreshTokenRepository.RevokeByTokenHash: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

func (r *refreshTokenRepository) RevokeAllByUserID(ctx context.Context, userID uuid.UUID) error {
	const query = `
		UPDATE app.refresh_tokens SET revoked_at = now()
		WHERE user_id = $1 AND revoked_at IS NULL`
	if _, err := r.pool.Exec(ctx, query, userID); err != nil {
		return fmt.Errorf("refreshTokenRepository.RevokeAllByUserID: %w", err)
	}
	return nil
}
