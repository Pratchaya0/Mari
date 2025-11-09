package user

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Init(ctx context.Context) error {
	const ddl = `
CREATE EXTENSION IF NOT EXISTS citext;
CREATE TABLE IF NOT EXISTS users (
	id SERIAL PRIMARY KEY,
	email CITEXT UNIQUE NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_users_email ON users (email);
`
	if _, err := r.pool.Exec(ctx, ddl); err != nil {
		return fmt.Errorf("init users table: %w", err)
	}
	return nil
}

func (r *Repository) Ensure(ctx context.Context, email string) error {
	const query = `
INSERT INTO users (email, created_at, updated_at)
VALUES ($1, $2, $2)
ON CONFLICT (email)
DO UPDATE SET updated_at = EXCLUDED.updated_at;
`
	now := time.Now().UTC()
	if _, err := r.pool.Exec(ctx, query, email, now); err != nil {
		return fmt.Errorf("upsert user: %w", err)
	}
	return nil
}
