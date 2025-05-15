package main

import (
	"Unbewohnte/SkilLab/internal/app"
	"Unbewohnte/SkilLab/internal/app/handler"
	"Unbewohnte/SkilLab/internal/app/middleware"
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/pkg/config"
	"Unbewohnte/SkilLab/internal/pkg/dbverify"
	"Unbewohnte/SkilLab/internal/pkg/jwt"
	"Unbewohnte/SkilLab/internal/pkg/migrator"
	"Unbewohnte/SkilLab/internal/repository"
	"Unbewohnte/SkilLab/internal/service"
	"fmt"
	"log"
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

	gormDB, err := gorm.Open(postgres.Open(connStr), &gorm.Config{
		NowFunc:                                  func() time.Time { return time.Now().UTC() },
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		panic(fmt.Sprintf("Database connection error: %v", err))
	}

	// Get underlying sql.DB for migrations
	sqlDB, err := gormDB.DB()
	if err != nil {
		panic(err)
	}
	defer sqlDB.Close()

	// Apply migrations
	migrationsDir := filepath.Join(exeDir, "migrations")
	if err := migrator.RunMigrations(sqlDB, migrationsDir); err != nil {
		panic(fmt.Sprintf("Migrations failed: %v", err))
	}

	models := []interface{}{
		&domain.User{},
		&domain.Role{},
	}

	// Verify schema before starting server
	if err := dbverify.VerifyAllTables(gormDB, models); err != nil {
		log.Fatalf("CRITICAL: Schema verification failed: %v", err)
		panic(err)
	}

	// Initialize JWT
	tokenManager := jwt.NewTokenManager(
		cfg.Auth.AccessSecret,
		cfg.Auth.RefreshSecret,
		time.Duration(cfg.Auth.AccessExpiry),
		time.Duration(cfg.Auth.RefreshExpiry),
	)

	// Initialize services
	authRepo := repository.NewAuthRepository(gormDB)
	authService := service.NewAuthService(authRepo, tokenManager)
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
