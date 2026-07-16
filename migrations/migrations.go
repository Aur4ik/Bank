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
			role TEXT NOT NULL DEFAULT 'user',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
		`,
		`
		ALTER TABLE users
		ADD COLUMN IF NOT EXISTS role TEXT NOT NULL DEFAULT 'user'
		`,
		`
		CREATE TABLE IF NOT EXISTS accounts (
			id BIGSERIAL PRIMARY KEY,
			user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			number TEXT NOT NULL UNIQUE,
			balance NUMERIC(18, 2) NOT NULL DEFAULT 0 CHECK (balance >= 0),
			currency CHAR(3) NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			status TEXT NOT NULL DEFAULT 'active'
		)
		`,
		`
		ALTER TABLE accounts
		ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'active'
		`,
		`
		CREATE TABLE IF NOT EXISTS transactions (
			id BIGSERIAL PRIMARY KEY,
			account_id BIGINT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
			type TEXT NOT NULL,
			amount NUMERIC(18, 2) NOT NULL CHECK (amount > 0),
			description TEXT,
			source_amount NUMERIC(18, 2),
			source_currency CHAR(3),
			target_amount NUMERIC(18, 2),
			target_currency CHAR(3),
			exchange_rate NUMERIC(18, 6),
			status TEXT NOT NULL DEFAULT 'completed',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
		`,
		`
		ALTER TABLE transactions
		ADD COLUMN IF NOT EXISTS source_amount NUMERIC(18, 2),
		ADD COLUMN IF NOT EXISTS source_currency CHAR(3),
		ADD COLUMN IF NOT EXISTS target_amount NUMERIC(18, 2),
		ADD COLUMN IF NOT EXISTS target_currency CHAR(3),
		ADD COLUMN IF NOT EXISTS exchange_rate NUMERIC(18, 6),
		ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'completed'
		`,
		`
		CREATE TABLE IF NOT EXISTS exchange_rates (
			id BIGSERIAL PRIMARY KEY,
			from_currency CHAR(3) NOT NULL,
			to_currency CHAR(3) NOT NULL,
			rate NUMERIC(18, 6) NOT NULL CHECK (rate > 0),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE(from_currency, to_currency)
		)
		`,
		`
		INSERT INTO exchange_rates(from_currency, to_currency, rate)
		VALUES
			('USD', 'KZT', 470.000000),
			('KZT', 'USD', 0.002128),
			('EUR', 'KZT', 510.000000),
			('KZT', 'EUR', 0.001961),
			('USD', 'EUR', 0.921000),
			('EUR', 'USD', 1.086000)
		ON CONFLICT (from_currency, to_currency)
		DO UPDATE SET rate = EXCLUDED.rate, updated_at = NOW()
		`,
	}

	for _, query := range queries {
		if _, err := db.Exec(ctx, query); err != nil {
			return fmt.Errorf("failed to run migration: %w", err)
		}
	}

	return nil
}
