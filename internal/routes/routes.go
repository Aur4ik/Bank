package routes

import (
	"github.com/Aur4ik/Bank_system/internal/handlers"
	"github.com/Aur4ik/Bank_system/internal/middleware"
	"github.com/Aur4ik/Bank_system/internal/utils"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	authHandler *handlers.AuthHandler,
	jwtManager *jwt.JWTManager,
) *gin.Engine {
	r := gin.Default()

	auth := r.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
	}

	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware(jwtManager))
	{
		api.GET("/me", authHandler.Me)
		api.POST("/accounts", authHandler.CreateAccount)
		api.GET("/accounts", authHandler.GetMyAccounts)
		api.POST("/accounts/:id/deposit", authHandler.Deposit)
		api.POST("/accounts/:id/withdraw", authHandler.Withdraw)
		api.POST("/accounts/:id/transfer", authHandler.Transfer)
		api.GET("/accounts/:id/transactions", authHandler.GetTransactions)
		api.GET("/accounts/:id/balance", authHandler.GetBalance)
	}

	admin := r.Group("/admin")
	admin.Use(middleware.AuthMiddleware(jwtManager), middleware.AdminMiddleware())
	{
		admin.GET("/me", authHandler.Me)
	}

	return r
}
