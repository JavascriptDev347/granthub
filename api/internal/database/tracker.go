package database

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
)

type traceKey struct{}

type traceState struct {
	startedAt time.Time
	sql       string
}

// queryTracer pgx.QueryTracer interfeysini bajaradi: xato va sekin
// so'rovlarni logga yozadi. Argumentlar yozilmaydi, ularda parol
// yoki shaxsiy ma'lumot bo'lishi mumkin.
type queryTracer struct {
	slowThreshold time.Duration
}

func (t *queryTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	return context.WithValue(ctx, traceKey{}, traceState{
		startedAt: time.Now(),
		sql:       data.SQL,
	})
}

func (t *queryTracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	state, ok := ctx.Value(traceKey{}).(traceState)
	if !ok {
		return
	}

	duration := time.Since(state.startedAt)
	attrs := []any{"sql", state.sql, "duration_ms", duration.Milliseconds()}

	switch {
	case data.Err != nil:
		slog.ErrorContext(ctx, "sql xatosi", append(attrs, "error", data.Err)...)
	case duration > t.slowThreshold:
		slog.WarnContext(ctx, "sekin sql", attrs...)
	default:
		slog.DebugContext(ctx, "sql", attrs...)
	}
}
