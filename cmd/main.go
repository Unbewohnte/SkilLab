package main

import (
	"Unbewohnte/SkilLab/internal/app"
	"Unbewohnte/SkilLab/internal/app/handler"
	"Unbewohnte/SkilLab/internal/app/middleware"
	"Unbewohnte/SkilLab/internal/pkg/config"
	"Unbewohnte/SkilLab/internal/pkg/jwt"
	"Unbewohnte/SkilLab/internal/repository"
	"Unbewohnte/SkilLab/internal/service"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func main() {
	cfg, err := config.LoadConfig("../configs/config.json")
	if err != nil {
		panic(err)
	}

	// Initialize database
	connStr := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Name,
	)

	db, err := sqlx.Connect("postgres", connStr)
	if err != nil {
		panic(fmt.Sprintf("Database connection error: %v", err))
	}

	// Initialize JWT
	tokenManager := jwt.NewTokenManager(
		cfg.Auth.AccessSecret,
		cfg.Auth.RefreshSecret,
		time.Duration(cfg.Auth.AccessExpiry),
		time.Duration(cfg.Auth.RefreshExpiry),
	)

	// Initialize services
	authRepo := repository.NewAuthRepository(db)
	authService := service.NewAuthService(authRepo, tokenManager)
	authHandler := handler.NewAuthHandler(authService)

	// Setup router
	router := app.NewRouter(authHandler)

	// Add protected routes
	protected := router.Group("/")
	protected.Use(middleware.JWTAuthorization(tokenManager))
	// protected.GET("/profile", userHandler.GetProfile) // Uncomment when userHandler exists

	// Start server
	port := ":8080"
	fmt.Printf("Server running on port %s\n", port)
	router.Run(port)
}
