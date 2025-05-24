package main

import (
	"Unbewohnte/SkilLab/internal/app"
	"Unbewohnte/SkilLab/internal/app/handler"
	"Unbewohnte/SkilLab/internal/app/middleware"
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/pkg/config"
	"Unbewohnte/SkilLab/internal/pkg/jwt"
	"Unbewohnte/SkilLab/internal/repository"
	"Unbewohnte/SkilLab/internal/service"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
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

	// Initialize database with auto-migrations
	gormDB, err := gorm.Open(postgres.Open(connStr), &gorm.Config{
		PrepareStmt:            true,
		SkipDefaultTransaction: true,
		NowFunc:                func() time.Time { return time.Now().UTC() },
	})
	if err != nil {
		panic(fmt.Sprintf("Database connection error: %v", err))
	}

	// Auto-migrate ALL models
	models := []interface{}{
		&domain.User{},
		&domain.Role{},
		&domain.Course{},
		// Add other models here
	}

	if err := gormDB.AutoMigrate(models...); err != nil {
		panic(fmt.Sprintf("Auto-migration failed: %v", err))
	}

	// Initialize JWT
	tokenManager := jwt.NewTokenManager(
		cfg.Auth.AccessSecret,
		cfg.Auth.RefreshSecret,
		time.Duration(cfg.Auth.AccessExpiry),
		time.Duration(cfg.Auth.RefreshExpiry),
	)

	// Initialize services
	userRepo := repository.NewUserRepository(gormDB)
	authService := service.NewUserService(userRepo, tokenManager)
	authHandler := handler.NewAuthHandler(authService)
	pageHandler := handler.NewPageHandler(service.CourseService{})
	courseHandler := handler.NewCourseHandler(service.CourseService{})

	// Setup router
	router := app.NewRouter(exeDir, tokenManager, app.NewHandlers(authHandler, pageHandler, courseHandler))

	// Add protected routes
	protected := router.Group("/")
	protected.Use(middleware.JWTAuthorization(tokenManager))

	// Start server
	port := fmt.Sprintf(":%d", cfg.Server.Port)
	fmt.Printf("Server running on port %s\n", port)
	router.Run(port)
}
