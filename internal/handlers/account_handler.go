package handlers

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Aur4ik/Bank_system/internal/dto"
	"github.com/Aur4ik/Bank_system/internal/models"
	"github.com/Aur4ik/Bank_system/internal/service"
	"github.com/gin-gonic/gin"
)

func (h AuthHandler) CreateAccount(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req dto.CreateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	account, err := h.authService.CreateAccount(c.Request.Context(), userID, req.Currency)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCurrency) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid currency"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create account"})
		return
	}

	c.JSON(http.StatusCreated, accountResponse(*account))
}
func (h AuthHandler) GetBalance(c *gin.Context) {
	userID, accountID, ok := userAndAccountID(c)
	if !ok {
		return
	}
	account, err := h.authService.GetBalance(c.Request.Context(), userID, accountID)
	if err != nil {
		writeBankError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.BalanceResponse{
		AccountID: account.ID,
		Number:    account.Number,
		Balance:   account.Balance,
		Currency:  account.Currency,
	})
}
func (h AuthHandler) GetMyAccounts(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	accounts, err := h.authService.GetMyAccounts(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get accounts"})
		return
	}

	response := make([]dto.AccountResponse, 0, len(accounts))
	for _, account := range accounts {
		response = append(response, accountResponse(account))
	}

	c.JSON(http.StatusOK, response)
}

func (h AuthHandler) Deposit(c *gin.Context) {
	h.changeBalance(c, h.authService.Deposit)
}

func (h AuthHandler) Withdraw(c *gin.Context) {
	h.changeBalance(c, h.authService.Withdraw)
}

func (h AuthHandler) Transfer(c *gin.Context) {
	userID, accountID, ok := userAndAccountID(c)
	if !ok {
		return
	}

	var req dto.TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	account, err := h.authService.Transfer(
		c.Request.Context(),
		userID,
		accountID,
		req.ToAccountID,
		req.ToAccountNumber,
		req.Amount,
		req.Description,
	)
	if err != nil {
		writeBankError(c, err)
		return
	}

	c.JSON(http.StatusOK, accountResponse(*account))
}

func (h AuthHandler) changeBalance(
	c *gin.Context,
	fn func(ctx context.Context, userID, accountID uint, amount, description string) (*models.Account, error),
) {
	userID, accountID, ok := userAndAccountID(c)
	if !ok {
		return
	}

	var req dto.MoneyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	account, err := fn(c.Request.Context(), userID, accountID, req.Amount, req.Description)
	if err != nil {
		writeBankError(c, err)
		return
	}

	c.JSON(http.StatusOK, accountResponse(*account))
}

func accountResponse(account models.Account) dto.AccountResponse {
	return dto.AccountResponse{
		ID:        account.ID,
		UserID:    account.UserID,
		Number:    account.Number,
		Balance:   account.Balance,
		Currency:  account.Currency,
		Status:    account.Status,
		CreatedAt: account.CreatedAt.Format(time.RFC3339),
	}
}
