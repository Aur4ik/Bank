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
	RETURNING id, user_id, number, balance, currency, status, created_at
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
		&account.Status,
		&account.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &account, nil
}
func (r *UserRepo) GetAccountById(ctx context.Context, userID, accountID uint) (*models.Account, error) {

	query := `
		SELECT id, user_id, number, balance, currency, status, created_at
		FROM accounts
		WHERE id = $1 AND user_id = $2
	`
	var account models.Account
	err := r.db.QueryRow(ctx, query, accountID, userID).Scan(
		&account.ID,
		&account.UserID,
		&account.Number,
		&account.Balance,
		&account.Currency,
		&account.Status,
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
func (r *UserRepo) GetAccountsByUserID(ctx context.Context, userID uint) ([]models.Account, error) {
	query := `
	SELECT id, user_id, number, balance, currency, status, created_at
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
			&account.Status,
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

	if err := createTransaction(ctx, tx, transactionInput{
		AccountID:      accountID,
		Type:           "deposit",
		Amount:         amount,
		Description:    description,
		SourceAmount:   amount,
		SourceCurrency: account.Currency,
		TargetAmount:   amount,
		TargetCurrency: account.Currency,
		ExchangeRate:   "1",
		Status:         "completed",
	}); err != nil {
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

	if err := createTransaction(ctx, tx, transactionInput{
		AccountID:      accountID,
		Type:           "withdraw",
		Amount:         amount,
		Description:    description,
		SourceAmount:   amount,
		SourceCurrency: account.Currency,
		TargetAmount:   amount,
		TargetCurrency: account.Currency,
		ExchangeRate:   "1",
		Status:         "completed",
	}); err != nil {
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

	creditAmount := amount
	exchangeRate := "1"
	if fromAccount.Currency != toAccount.Currency {
		rate, err := getExchangeRate(ctx, tx, fromAccount.Currency, toAccount.Currency)
		if err != nil {
			return nil, err
		}

		convertedAmount, err := convertAmount(ctx, tx, amount, rate)
		if err != nil {
			return nil, err
		}

		creditAmount = convertedAmount
		exchangeRate = rate
	}

	if err := addToAccount(ctx, tx, toAccount.ID, creditAmount); err != nil {
		return nil, err
	}

	if err := createTransaction(ctx, tx, transactionInput{
		AccountID:      fromAccountID,
		Type:           "transfer_out",
		Amount:         amount,
		Description:    description,
		SourceAmount:   amount,
		SourceCurrency: fromAccount.Currency,
		TargetAmount:   creditAmount,
		TargetCurrency: toAccount.Currency,
		ExchangeRate:   exchangeRate,
		Status:         "completed",
	}); err != nil {
		return nil, err
	}
	if err := createTransaction(ctx, tx, transactionInput{
		AccountID:      toAccount.ID,
		Type:           "transfer_in",
		Amount:         creditAmount,
		Description:    description,
		SourceAmount:   amount,
		SourceCurrency: fromAccount.Currency,
		TargetAmount:   creditAmount,
		TargetCurrency: toAccount.Currency,
		ExchangeRate:   exchangeRate,
		Status:         "completed",
	}); err != nil {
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
			SELECT id, user_id, number, balance, currency, status, created_at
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
			&account.Status,
			&account.CreatedAt,
		)
	} else {
		err = tx.QueryRow(
			ctx,
			`
			SELECT id, user_id, number, balance, currency, status, created_at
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
			&account.Status,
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
	RETURNING id, user_id, number, balance, currency, status, created_at
	`, operator)

	err := tx.QueryRow(ctx, query, amount, accountID, userID).Scan(
		&account.ID,
		&account.UserID,
		&account.Number,
		&account.Balance,
		&account.Currency,
		&account.Status,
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
		RETURNING id, user_id, number, balance, currency, status, created_at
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
		&account.Status,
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

type transactionInput struct {
	AccountID      uint
	Type           string
	Amount         string
	Description    string
	SourceAmount   string
	SourceCurrency string
	TargetAmount   string
	TargetCurrency string
	ExchangeRate   string
	Status         string
}

func createTransaction(ctx context.Context, tx pgx.Tx, input transactionInput) error {
	_, err := tx.Exec(
		ctx,
		`
		INSERT INTO transactions(
			account_id,
			type,
			amount,
			description,
			source_amount,
			source_currency,
			target_amount,
			target_currency,
			exchange_rate,
			status
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		`,
		input.AccountID,
		input.Type,
		input.Amount,
		input.Description,
		input.SourceAmount,
		input.SourceCurrency,
		input.TargetAmount,
		input.TargetCurrency,
		input.ExchangeRate,
		input.Status,
	)

	return err
}
