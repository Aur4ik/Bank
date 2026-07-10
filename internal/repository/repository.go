package repository

import (
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepo {
	return &UserRepo{db: db}
}

var ErrUserNotFound = errors.New("user not found")
var ErrAccountNotFound = errors.New("account not found")
var ErrInsufficientFunds = errors.New("insufficient funds")
var ErrCurrencyMismatch = errors.New("currency mismatch")
var ErrSameAccount = errors.New("cannot transfer to the same account")
var ErrExchangeRateNotFound = errors.New("exchange rate not found")