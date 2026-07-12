package handlers

import (
	"net/http"
	"time"

	"github.com/Aur4ik/Bank_system/internal/dto"
	"github.com/Aur4ik/Bank_system/internal/models"
	"github.com/gin-gonic/gin"
)

func (h AuthHandler) GetTransactions(c *gin.Context) {
	userID, accountID, ok := userAndAccountID(c)
	if !ok {
		return
	}

	transactions, err := h.authService.GetTransactions(c.Request.Context(), userID, accountID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get transactions"})
		return
	}

	response := make([]dto.TransactionResponse, 0, len(transactions))
	for _, transaction := range transactions {
		response = append(response, transactionResponse(transaction))
	}

	c.JSON(http.StatusOK, response)
}

func transactionResponse(transaction models.Transaction) dto.TransactionResponse {
	return dto.TransactionResponse{
		ID:             transaction.ID,
		AccountID:      transaction.AccountID,
		Type:           transaction.Type,
		Amount:         transaction.Amount,
		Description:    transaction.Description,
		SourceAmount:   transaction.SourceAmount,
		SourceCurrency: transaction.SourceCurrency,
		TargetAmount:   transaction.TargetAmount,
		TargetCurrency: transaction.TargetCurrency,
		ExchangeRate:   transaction.ExchangeRate,
		Status:         transaction.Status,
		CreatedAt:      transaction.CreatedAt.Format(time.RFC3339),
	}
}
