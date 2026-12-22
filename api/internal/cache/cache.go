package cache

import (
	"context"
	"errors"
	"time"
)

// ErrCacheMiss kalit yo'q yoki muddati tugagan.
var ErrCacheMiss = errors.New("cache miss")

type Cache interface {
	Get(ctx context.Context, key string, destination any) error
	Set(ctx context.Context, key string, value any, ttl time.Duration) error
	Delete(ctx context.Context, keys ...string) error

	// Increment sanoqni bittaga oshirib, yangi qiymatni qaytaradi.
	Increment(ctx context.Context, key string, ttl time.Duration) (int64, error)
}
