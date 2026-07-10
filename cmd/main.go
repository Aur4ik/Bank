package main

import (
	"context"
	"log"

	"github.com/Aur4ik/Bank_system/internal/config"
	"github.com/Aur4ik/Bank_system/internal/database"
	"github.com/Aur4ik/Bank_system/internal/handlers"
	"github.com/Aur4ik/Bank_system/internal/repository"
	"github.com/Aur4ik/Bank_system/internal/routes"
	"github.com/Aur4ik/Bank_system/internal/service"
	"github.com/Aur4ik/Bank_system/internal/utils"
	"github.com/Aur4ik/Bank_system/migrations"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("failed to load config: ", err)
	}

	db, err := database.NewPostgresPool(cfg.DatabaseURL())
	if err != nil {
		log.Fatal("failed to connect to database: ", err)
	}
	defer db.Close()

	if err := migrations.Run(context.Background(), db); err != nil {
		log.Fatal("failed to run migrations: ", err)
	}

	userRepo := repository.NewUserRepository(db)

	jwtManager := jwt.NewJWTManager(cfg.JWTSecret)

	authService := service.NewAuthService(userRepo, jwtManager)

	authHandler := handlers.NewAuthHandler(authService)

	r := routes.SetupRoutes(authHandler, jwtManager)

	log.Println("server started on :8080")

	if err := r.Run(":8080"); err != nil {
		log.Fatal("failed to start server: ", err)
	}
}
