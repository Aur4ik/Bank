package repository

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/Aur4ik/Bank_system/internal/models"
	"github.com/jackc/pgx/v5"
)

func (r *UserRepo) CreateAccount(ctx context.Context, userID uint, currency string) (*models.Account, error) {
	query := `
	INSERT INTO accounts(user_id, number, currency)
	VALUES ($1, $2, $3)
	RETURNING id, user_id, number, balance, currency, created_at
	`

	accountNumber, err := generateAccountNumber()
	if err != nil {
		return nil, err
	}

	var account models.Account
	err = r.db.QueryRow(
		ctx,
		query,
		userID,
		accountNumber,
		strings.ToUpper(currency),
	).Scan(
		&account.ID,
		&account.UserID,
		&account.Number,
		&account.Balance,
		&account.Currency,
		&account.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &account, nil
}

func (r *UserRepo) GetAccountsByUserID(ctx context.Context, userID uint) ([]models.Account, error) {
	query := `
	SELECT id, user_id, number, balance, currency, created_at
	FROM accounts
	WHERE user_id = $1
	ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	accounts := make([]models.Account, 0)
	for rows.Next() {
		var account models.Account
		if err := rows.Scan(
			&account.ID,
			&account.UserID,
			&account.Number,
			&account.Balance,
			&account.Currency,
			&account.CreatedAt,
		); err != nil {
			return nil, err
		}
		accounts = append(accounts, account)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return accounts, nil
}

func (r *UserRepo) Deposit(ctx context.Context, userID, accountID uint, amount, description string) (*models.Account, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	account, err := updateAccountBalance(ctx, tx, accountID, userID, amount, "+")
	if err != nil {
		return nil, err
	}

	if err := createTransaction(ctx, tx, accountID, "deposit", amount, description); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return account, nil
}

func (r *UserRepo) Withdraw(ctx context.Context, userID, accountID uint, amount, description string) (*models.Account, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	account, err := withdrawFromAccount(ctx, tx, accountID, userID, amount)
	if err != nil {
		return nil, err
	}

	if err := createTransaction(ctx, tx, accountID, "withdraw", amount, description); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return account, nil
}

func (r *UserRepo) Transfer(ctx context.Context, userID, fromAccountID, toAccountID uint, toAccountNumber, amount, description string) (*models.Account, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	fromAccount, err := withdrawFromAccount(ctx, tx, fromAccountID, userID, amount)
	if err != nil {
		return nil, err
	}

	toAccount, err := findTargetAccount(ctx, tx, toAccountID, strings.TrimSpace(toAccountNumber))
	if err != nil {
		return nil, err
	}

	if fromAccount.ID == toAccount.ID {
		return nil, ErrSameAccount
	}
	if fromAccount.Currency != toAccount.Currency {
		return nil, ErrCurrencyMismatch
	}

	if err := addToAccount(ctx, tx, toAccount.ID, amount); err != nil {
		return nil, err
	}

	if err := createTransaction(ctx, tx, fromAccountID, "transfer_out", amount, description); err != nil {
		return nil, err
	}
	if err := createTransaction(ctx, tx, toAccount.ID, "transfer_in", amount, description); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return fromAccount, nil
}

func generateAccountNumber() (string, error) {
	bytes := make([]byte, 8)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	return "KZ" + strings.ToUpper(hex.EncodeToString(bytes)), nil
}

func findTargetAccount(ctx context.Context, tx pgx.Tx, toAccountID uint, toAccountNumber string) (*models.Account, error) {
	var account models.Account

	var err error
	if toAccountID != 0 {
		err = tx.QueryRow(
			ctx,
			`
			SELECT id, user_id, number, balance, currency, created_at
			FROM accounts
			WHERE id = $1
			`,
			toAccountID,
		).Scan(
			&account.ID,
			&account.UserID,
			&account.Number,
			&account.Balance,
			&account.Currency,
			&account.CreatedAt,
		)
	} else {
		err = tx.QueryRow(
			ctx,
			`
			SELECT id, user_id, number, balance, currency, created_at
			FROM accounts
			WHERE number = $1
			`,
			toAccountNumber,
		).Scan(
			&account.ID,
			&account.UserID,
			&account.Number,
			&account.Balance,
			&account.Currency,
			&account.CreatedAt,
		)
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrAccountNotFound
	}
	if err != nil {
		return nil, err
	}

	return &account, nil
}

func addToAccount(ctx context.Context, tx pgx.Tx, accountID uint, amount string) error {
	_, err := tx.Exec(
		ctx,
		`
		UPDATE accounts
		SET balance = balance + $1
		WHERE id = $2
		`,
		amount,
		accountID,
	)

	return err
}

func updateAccountBalance(ctx context.Context, tx pgx.Tx, accountID, userID uint, amount, operator string) (*models.Account, error) {
	var account models.Account
	query := fmt.Sprintf(`
	UPDATE accounts
	SET balance = balance %s $1
	WHERE id = $2 AND user_id = $3
	RETURNING id, user_id, number, balance, currency, created_at
	`, operator)

	err := tx.QueryRow(ctx, query, amount, accountID, userID).Scan(
		&account.ID,
		&account.UserID,
		&account.Number,
		&account.Balance,
		&account.Currency,
		&account.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrAccountNotFound
	}
	if err != nil {
		return nil, err
	}

	return &account, nil
}

func withdrawFromAccount(ctx context.Context, tx pgx.Tx, accountID, userID uint, amount string) (*models.Account, error) {
	var account models.Account
	err := tx.QueryRow(
		ctx,
		`
		UPDATE accounts
		SET balance = balance - $1
		WHERE id = $2 AND user_id = $3 AND balance >= $1
		RETURNING id, user_id, number, balance, currency, created_at
		`,
		amount,
		accountID,
		userID,
	).Scan(
		&account.ID,
		&account.UserID,
		&account.Number,
		&account.Balance,
		&account.Currency,
		&account.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrInsufficientFunds
	}
	if err != nil {
		return nil, err
	}

	return &account, nil
}

func createTransaction(ctx context.Context, tx pgx.Tx, accountID uint, transactionType, amount, description string) error {
	_, err := tx.Exec(
		ctx,
		`
		INSERT INTO transactions(account_id, type, amount, description)
		VALUES ($1, $2, $3, $4)
		`,
		accountID,
		transactionType,
		amount,
		description,
	)

	return err
}
