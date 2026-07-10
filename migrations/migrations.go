package migrations

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Run(ctx context.Context, db *pgxpool.Pool) error {
	queries := []string{
		`
		CREATE TABLE IF NOT EXISTS users (
			id BIGSERIAL PRIMARY KEY,
			name TEXT NOT NULL,
			email TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
		`,
		`
		CREATE TABLE IF NOT EXISTS accounts (
			id BIGSERIAL PRIMARY KEY,
			user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			number TEXT NOT NULL UNIQUE,
			balance NUMERIC(18, 2) NOT NULL DEFAULT 0 CHECK (balance >= 0),
			currency CHAR(3) NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
		`,
		`
		CREATE TABLE IF NOT EXISTS transactions (
			id BIGSERIAL PRIMARY KEY,
			account_id BIGINT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
			type TEXT NOT NULL,
			amount NUMERIC(18, 2) NOT NULL CHECK (amount > 0),
			description TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		`,`
		)
			CREATE TABLE IF NOT EXISTS exchange_rates (
			id BIGSERIAL PRIMARY KEY,
			from_currency CHAR(3) NOT NULL,
			to_currency CHAR(3) NOT NULL,
			rate NUMERIC(18, 6) NOT NULL CHECK (rate > 0),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE(from_currency, to_currency)
		)
		`,

	}

	for _, query := range queries {
		if _, err := db.Exec(ctx, query); err != nil {
			return fmt.Errorf("failed to run migration: %w", err)
		}
	}

	return nil
}
