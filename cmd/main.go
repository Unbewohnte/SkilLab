package main

import (
	"Unbewohnte/SkilLab/internal/app"
	"Unbewohnte/SkilLab/internal/app/handler"
	"Unbewohnte/SkilLab/internal/app/middleware"
	"Unbewohnte/SkilLab/internal/pkg/config"
	"Unbewohnte/SkilLab/internal/pkg/jwt"
	"Unbewohnte/SkilLab/internal/pkg/migrator"
	"Unbewohnte/SkilLab/internal/repository"
	"Unbewohnte/SkilLab/internal/service"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func main() {
	exePath, err := os.Executable()
	if err != nil {
		panic(err)
	}
	exeDir := filepath.Dir(exePath)

	cfg, err := config.LoadConfig(filepath.Join(exeDir, "configs/config.yaml"))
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

	// Apply migrations
	migrationsDir := filepath.Join(exeDir, "migrations")
	if err := migrator.RunMigrations(db, migrationsDir); err != nil {
		panic(fmt.Sprintf("Migrations failed: %v", err))
	}

	migrator.RollbackMigrations(db, migrationsDir, 1)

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
	pageHandler := handler.NewPageHandler(service.CourseService{})

	// Setup router
	router := app.NewRouter(exeDir, app.NewHandlers(authHandler, pageHandler))

	// Add protected routes
	protected := router.Group("/")
	protected.Use(middleware.JWTAuthorization(tokenManager))
	// protected.GET("/profile", userHandler.GetProfile) // Uncomment when userHandler exists

	// Start server
	port := fmt.Sprintf(":%d", cfg.Server.Port)
	fmt.Printf("Server running on port %s\n", port)
	router.Run(port)
}
