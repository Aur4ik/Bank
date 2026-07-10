package service

import (
	"context"

	"github.com/Aur4ik/Bank_system/internal/models"
)

func (s *AuthService) GetTransactions(ctx context.Context, userID, accountID uint) ([]models.Transaction, error) {
	return s.userRepo.GetTransactions(ctx, userID, accountID)
}
