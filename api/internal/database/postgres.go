package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	maxConns          = 10
	minConns          = 2
	maxConnLifetime   = time.Hour
	maxConnIdleTime   = 30 * time.Minute
	pingTimeout       = 5 * time.Second
	slowQueryDuration = 100 * time.Millisecond
)

func NewPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	poolConfig, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	poolConfig.MaxConns = maxConns
	poolConfig.MinConns = minConns
	poolConfig.MaxConnLifetime = maxConnLifetime
	poolConfig.MaxConnIdleTime = maxConnIdleTime
	poolConfig.ConnConfig.Tracer = &queryTracer{slowThreshold: slowQueryDuration}

	// Bitta sekin so'rov yoki unutilgan tranzaksiya ulanishni
	// cheksiz band qilib turmasligi uchun. Qiymatlar millisekundda.
	params := poolConfig.ConnConfig.RuntimeParams
	params["application_name"] = "granthub-api"
	params["statement_timeout"] = "30000"
	params["lock_timeout"] = "5000"
	params["idle_in_transaction_session_timeout"] = "15000"

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping: %w", err)
	}

	return pool, nil
}
