package database

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// Querier abstracts *pgxpool.Pool and pgx.Tx so repositories can run
// inside or outside a transaction without changes.
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconnCommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// pgconnCommandTag aliases pgconn.CommandTag to avoid extra import noise.
// (Kept simple: use pgconn directly in implementation below.)
type pgconnCommandTag = interface{ RowsAffected() int64 }