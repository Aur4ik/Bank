package service

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/Aur4ik/Bank_system/internal/models"
	"github.com/Aur4ik/Bank_system/internal/repository"
)

func (s *AuthService) CreateAccount(ctx context.Context, userID uint, currency string) (*models.Account, error) {
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if len(currency) != 3 {
		return nil, ErrInvalidCurrency
	}

	return s.userRepo.CreateAccount(ctx, userID, currency)
}

func (s *AuthService) GetMyAccounts(ctx context.Context, userID uint) ([]models.Account, error) {
	return s.userRepo.GetAccountsByUserID(ctx, userID)
}

func (s *AuthService) Deposit(ctx context.Context, userID, accountID uint, amount, description string) (*models.Account, error) {
	account, err := s.userRepo.GetAccountById(ctx, userID, accountID)
	if err != nil {
		return nil, mapBankError(err)
	}
	if err := validateAccount(account); err != nil {
		return nil, err
	}

	if err := validateAmount(amount); err != nil {
		return nil, err
	}

	account, err = s.userRepo.Deposit(ctx, userID, accountID, amount, description)
	return account, mapBankError(err)
}

func (s *AuthService) Withdraw(ctx context.Context, userID, accountID uint, amount, description string) (*models.Account, error) {
	fromAccount, err := s.userRepo.GetAccountById(ctx, userID, accountID)
	if err != nil {
		return nil, mapBankError(err)
	}
	if err := validateAccount(fromAccount); err != nil {
		return nil, err
	}

	if err := validateAmount(amount); err != nil {
		return nil, err
	}

	account, err := s.userRepo.Withdraw(ctx, userID, accountID, amount, description)
	return account, mapBankError(err)
}
func (s *AuthService) GetBalance(ctx context.Context, userID, accountID uint) (*models.Account, error) {
	account, err := s.userRepo.GetAccountById(ctx, userID, accountID)
	return account, mapBankError(err)
}
func (s *AuthService) Transfer(ctx context.Context, userID, fromAccountID, toAccountID uint, toAccountNumber, amount, description string) (*models.Account, error) {
	toAccountNumber = strings.TrimSpace(toAccountNumber)
	if toAccountID == 0 && toAccountNumber == "" {
		return nil, ErrAccountNotFound
	}
	fromAccount, err := s.userRepo.GetAccountById(ctx, userID, fromAccountID)
	if err != nil {
		return nil, mapBankError(err)
	}
	if err := validateAccount(fromAccount); err != nil {
		return nil, err
	}

	if err := validateAmount(amount); err != nil {
		return nil, err
	}

	account, err := s.userRepo.Transfer(ctx, userID, fromAccountID, toAccountID, toAccountNumber, amount, description)
	return account, mapBankError(err)
}

func validateAmount(amount string) error {
	value, err := strconv.ParseFloat(amount, 64)
	if err != nil || value <= 0 {
		return ErrInvalidAmount
	}

	return nil
}
func validateAccount(account *models.Account) error {
	if account.Status == "blocked" {
		return ErrAccountBlocked
	}
	if account.Status == "closed" {
		return ErrAccountClosed
	}
	return nil
}

func mapBankError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, repository.ErrAccountNotFound) {
		return ErrAccountNotFound
	}
	if errors.Is(err, repository.ErrInsufficientFunds) {
		return ErrInsufficientFunds
	}
	if errors.Is(err, repository.ErrCurrencyMismatch) {
		return ErrCurrencyMismatch
	}
	if errors.Is(err, repository.ErrSameAccount) {
		return ErrSameAccount
	}
	if errors.Is(err, repository.ErrExchangeRateNotFound) {
		return ErrExchangeRateNotFound
	}

	return err
}
