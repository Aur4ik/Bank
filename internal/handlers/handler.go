package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/Aur4ik/Bank_system/internal/service"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

func currentUserID(c *gin.Context) (uint, bool) {
	userID, ok := c.Get("userID")
	if !ok {
		return 0, false
	}

	id, ok := userID.(uint)
	return id, ok
}

func userAndAccountID(c *gin.Context) (uint, uint, bool) {
	userID, ok := currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return 0, 0, false
	}

	accountID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid account id"})
		return 0, 0, false
	}

	return userID, uint(accountID), true
}

func writeBankError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidAmount):
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid amount"})
	case errors.Is(err, service.ErrAccountNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "account not found"})
	case errors.Is(err, service.ErrInsufficientFunds):
		c.JSON(http.StatusConflict, gin.H{"error": "insufficient funds"})
	case errors.Is(err, service.ErrCurrencyMismatch):
		c.JSON(http.StatusConflict, gin.H{"error": "currency mismatch"})
	case errors.Is(err, service.ErrSameAccount):
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot transfer to the same account"})
	case errors.Is(err, service.ErrExchangeRateNotFound):
		c.JSON(http.StatusConflict, gin.H{"error": "exchange rate not found"})
	case errors.Is(err, service.ErrAccountBlocked):
		c.JSON(http.StatusConflict, gin.H{"error": "account has been blocked"})
	case errors.Is(err, service.ErrAccountClosed):
		c.JSON(http.StatusConflict, gin.H{"error": "account has been closed"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "bank operation failed"})
	}
}
