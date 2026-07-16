package service

import "errors"

var (
	ErrUserAlreadyExists    = errors.New("user already exists")
	ErrUserNotFound         = errors.New("user not found")
	ErrInvalidCredentials   = errors.New("invalid email or password")
	ErrInvalidCurrency      = errors.New("invalid currency")
	ErrInvalidAmount        = errors.New("invalid amount")
	ErrAccountNotFound      = errors.New("account not found")
	ErrInsufficientFunds    = errors.New("insufficient funds")
	ErrCurrencyMismatch     = errors.New("currency mismatch")
	ErrSameAccount          = errors.New("cannot transfer to the same account")
	ErrExchangeRateNotFound = errors.New("exchange rate not found")
	ErrAccountBlocked       = errors.New("account has been blocked")
	ErrAccountClosed        = errors.New("account has been closed")
)
