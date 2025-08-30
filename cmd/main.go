package main

import (
	"Unbewohnte/SkilLab/internal/app"
	"Unbewohnte/SkilLab/internal/app/handler"
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/pkg/config"
	"Unbewohnte/SkilLab/internal/pkg/jwt"
	"Unbewohnte/SkilLab/internal/pkg/locale"
	"Unbewohnte/SkilLab/internal/pkg/sandbox"
	"Unbewohnte/SkilLab/internal/repository"
	"Unbewohnte/SkilLab/internal/service"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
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
		&domain.Part{},
		&domain.TestCase{},
		&domain.Completion{},
		&domain.Submission{},
		&domain.TestResult{},
		&domain.Tag{},
		&domain.CourseFile{},
		&domain.PartFile{},
		&domain.Enrollment{},
		&domain.PartMedia{},
		&domain.AdminAction{},
		&domain.Thumbnail{},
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
	roleRepo := repository.NewRoleRepository(gormDB)
	userRepo := repository.NewUserRepository(gormDB)
	userService := service.NewUserService(userRepo, roleRepo, tokenManager)
	authHandler := handler.NewAuthHandler(userService, userRepo)
	courseRepo := repository.NewCourseRepository(gormDB)
	partRepo := repository.NewPartRepository(gormDB)
	completionRepo := repository.NewCompletionRepository(gormDB)
	courseService := service.NewCourseService(courseRepo, partRepo, completionRepo)
	submissionRepo := repository.NewSubmissionRepository(gormDB)
	submissionService := service.NewSubmissionService(submissionRepo)
	dockerExec, err := sandbox.NewDockerExecutor()
	if err != nil {
		panic(err)
	}

	graderService := service.NewGraderService(dockerExec)
	mediaRepo := repository.NewPartMediaRepository(gormDB)
	partService := service.NewPartService(
		partRepo,
		userRepo,
		courseRepo,
		graderService,
		completionRepo,
		mediaRepo,
	)
	completionService := service.NewCompletionService(completionRepo)
	courseHandler := handler.NewCourseHandler(courseService, userRepo, partService)
	codeService := service.NewCodeService(dockerExec, partRepo, submissionRepo)
	codeHandler := handler.NewCodeHandler(codeService)
	submissionHandler := handler.NewSubmissionHandler(submissionService, partService)
	userCourseRepo := repository.NewUserCourseRepository(gormDB)
	enrollmentService := service.NewEnrollmentService(userCourseRepo, courseRepo)
	enrollmentHandler := handler.NewEnrollmentHandler(enrollmentService)

	adminRepo := repository.NewAdminRepository(gormDB)
	adminService := service.NewAdminService(adminRepo, userRepo)
	adminHandler := handler.NewAdminHandler(adminService)
	partHandler := handler.NewPartHandler(partService)

	localesPath := filepath.Join(exeDir, cfg.Locales.Path)
	translator := locale.NewTranslator(localesPath, "en")
	localeHandler := handler.NewLocaleHandler(translator)

	pageHandler := handler.NewPageHandler(
		courseService,
		userRepo,
		userService,
		partService,
		completionService,
		enrollmentService,
		adminService,
	)

	// Migrate roles
	ctx := context.Background()
	for roleName, role := range cfg.Roles {
		role.Name = roleName

		existingRole, err := roleRepo.GetByName(ctx, role.Name)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Role doesn't exist, create it
			_, createErr := roleRepo.Create(ctx, role)
			if createErr != nil {
				panic(fmt.Sprintf("Failed to create %s role: %v", role.Name, createErr))
			}
			continue // Skip to next role
		} else if err != nil {
			panic(fmt.Sprintf("Error checking for %s role: %v", role.Name, err))
		}

		// Only update if permissions changed
		if !reflect.DeepEqual(existingRole.Permissions, role.Permissions) {
			existingRole.Permissions = role.Permissions
			if err := gormDB.Save(existingRole).Error; err != nil {
				panic(fmt.Sprintf("Failed to update %s role: %v", role.Name, err))
			}
		}
	}

	// Setup router
	router := app.NewRouter(
		filepath.Join(exeDir, cfg.Web.Path),
		localesPath,
		gormDB,
		tokenManager,
		app.NewHandlers(
			authHandler,
			pageHandler,
			courseHandler,
			codeHandler,
			submissionHandler,
			enrollmentHandler,
			partHandler,
			adminHandler,
			localeHandler,
		),
		app.NewServices(courseService, partService, enrollmentService),
		translator,
	)

	// Start server
	port := fmt.Sprintf(":%d", cfg.Server.Port)
	fmt.Printf("Server running on port %s\n", port)
	router.Run(port)
}
