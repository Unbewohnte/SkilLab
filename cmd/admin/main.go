/*
SkilLab Admin CLI
Copyright (C) 2026 Kasianov (Unbewohnte) Nikolai Alexeyevich

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program.  If not, see <https://www.gnu.org/licenses/>.
*/

package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/pkg/config"
	"Unbewohnte/SkilLab/internal/pkg/email"
	"Unbewohnte/SkilLab/internal/pkg/jwt"
	"Unbewohnte/SkilLab/internal/repository"
	"Unbewohnte/SkilLab/internal/service"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	action     string
	userEmail  string
	password   string
	configPath string
	debug      bool
	force      bool
)

func init() {
	flag.StringVar(&action, "action", "", "Action to perform: create-admin, grant-admin, revoke-admin, list-admins, init-roles")
	flag.StringVar(&userEmail, "email", "", "User email for the action")
	flag.StringVar(&password, "password", "", "Password for new admin user (create-admin only)")
	flag.StringVar(&configPath, "config", "configs/config.yaml", "Path to config file")
	flag.BoolVar(&debug, "debug", false, "Enable debug logging")
	flag.BoolVar(&force, "force", false, "Force action even if it might be dangerous")
	flag.Parse()
}

func main() {
	if action == "" {
		printUsage()
		os.Exit(1)
	}

	// Load configuration
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("❌ Failed to load config: %v", err)
	}

	// Initialize database connection
	db, err := initDatabase(cfg.Database)
	if err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	roleRepo := repository.NewRoleRepository(db)
	verificationRepo := repository.NewVerificationRepository(db)

	// Initialize services with proper dependencies
	tokenManager := jwt.NewTokenManager(
		cfg.Auth.AccessSecret,
		cfg.Auth.RefreshSecret,
		time.Duration(cfg.Auth.AccessExpiry),
		time.Duration(cfg.Auth.RefreshExpiry),
	)

	// Create dummy email service (we won't actually send emails in CLI mode)
	emailService := email.New(email.Config{})

	// Initialize services
	userService := service.NewUserService(
		userRepo,
		roleRepo,
		tokenManager,
		verificationRepo,
		emailService,
		cfg.EmailConfig,
		cfg.PublicURL,
	)

	roleService := service.NewRoleService(roleRepo)

	// Execute the requested action
	ctx := context.Background()
	switch action {
	case "create-admin":
		createAdmin(ctx, userService, roleService, userEmail, password)
	case "grant-admin":
		grantAdmin(ctx, userService, roleService, userEmail)
	case "revoke-admin":
		revokeAdmin(ctx, userService, roleService, userEmail)
	case "list-admins":
		listAdmins(ctx, userRepo)
	case "init-roles":
		initRoles(ctx, roleService, cfg.Roles)
	default:
		log.Fatalf("❌ Unknown action: %s", action)
	}
}

func printUsage() {
	fmt.Println(`SkilLab Admin CLI Tool

Usage:
  admin_tool --action=<action> [options]

Available Actions:
  create-admin     Create a new admin user account
  grant-admin      Grant admin privileges to an existing user
  revoke-admin     Revoke admin privileges from a user
  list-admins      List all users with admin privileges
  init-roles       Initialize roles from config (idempotent)

Common Options:
  --email=<email>        User email address
  --config=<path>        Path to config file (default: configs/config.yaml)
  --debug                Enable debug logging
  --force                Force potentially dangerous operations

Action-Specific Options:
  create-admin:
    --password=<password>  Password for the new admin account (required)

Examples:
  # Create initial admin account
  ./admin_tool --action=create-admin --email=admin@example.com --password=secure123
  
  # Grant admin privileges to existing user
  ./admin_tool --action=grant-admin --email=user@example.com
  
  # List all admin users
  ./admin_tool --action=list-admins
  
  # Initialize roles from config
  ./admin_tool --action=init-roles`)
}

func initDatabase(dbConfig domain.Database) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		dbConfig.Host,
		dbConfig.Port,
		dbConfig.User,
		dbConfig.Password,
		dbConfig.Name,
	)

	logLevel := logger.Silent
	if debug {
		logLevel = logger.Info
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// Auto-migrate essential tables
	if debug {
		log.Println("🔍 Running auto-migration for essential tables...")
	}
	err = db.AutoMigrate(&domain.User{}, &domain.Role{}, &domain.UserRole{})
	if err != nil {
		return nil, fmt.Errorf("migration failed: %v", err)
	}

	if debug {
		log.Println("✅ Database connection established and migrations applied")
	}
	return db, nil
}

func createAdmin(ctx context.Context, userService *service.UserService, roleService *service.RoleService, email, password string) {
	// Validate input
	if email == "" {
		log.Fatal("❌ Email is required for create-admin action")
	}
	if password == "" {
		log.Fatal("❌ Password is required for create-admin action")
	}
	if len(password) < 8 {
		log.Fatal("❌ Password must be at least 8 characters long")
	}

	// Check if user already exists
	existingUser, err := userService.UserRepo.GetByEmail(ctx, email)
	if err == nil && existingUser != nil {
		if !force {
			log.Fatalf("❌ User already exists: %s\nUse --force to grant admin privileges to this existing user instead", email)
		}
		log.Printf("⚠️  User already exists: %s. Proceeding to grant admin privileges...", email)
		grantAdminRole(ctx, userService, roleService, existingUser.ID)
		return
	}

	log.Printf("🔧 Creating new admin account: %s", email)

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("❌ Failed to hash password: %v", err)
	}

	// Create user
	user := domain.User{
		Email:        email,
		PasswordHash: string(hashedPassword),
		IsVerified:   true, // Skip email verification for admin accounts
		IsActive:     true, // Activate immediately
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	createdUser, err := userService.UserRepo.Create(ctx, user)
	if err != nil {
		log.Fatalf("❌ Failed to create user: %v", err)
	}

	log.Printf("✅ User created successfully: %s", email)

	// Grant admin role
	grantAdminRole(ctx, userService, roleService, createdUser.ID)

	// Verify the user has admin privileges
	hasAdmin, err := userService.UserRepo.HasRole(ctx, createdUser.ID, "admin")
	if err != nil {
		log.Fatalf("❌ Failed to verify admin role: %v", err)
	}
	if hasAdmin {
		log.Printf("✅ Admin privileges granted successfully to: %s", email)
		log.Println("🎉 Initial admin setup completed successfully!")
	} else {
		log.Fatalf("❌ Failed to grant admin privileges to user")
	}
}

func grantAdmin(ctx context.Context, userService *service.UserService, roleService *service.RoleService, email string) {
	if email == "" {
		log.Fatal("❌ Email is required for grant-admin action")
	}

	user, err := userService.UserRepo.GetByEmail(ctx, email)
	if err != nil {
		log.Fatalf("❌ User not found: %s", email)
	}

	log.Printf("🔧 Granting admin privileges to: %s", email)

	// Check if user already has admin role
	hasAdmin, err := userService.UserRepo.HasRole(ctx, user.ID, "admin")
	if err != nil {
		log.Fatalf("❌ Failed to check existing roles: %v", err)
	}

	if hasAdmin && !force {
		log.Fatalf("❌ User already has admin privileges: %s\nUse --force to proceed anyway", email)
	}

	if hasAdmin {
		log.Printf("⚠️  User already has admin privileges, but proceeding due to --force flag")
	}

	grantAdminRole(ctx, userService, roleService, user.ID)

	// Verify
	hasAdmin, err = userService.UserRepo.HasRole(ctx, user.ID, "admin")
	if err != nil {
		log.Fatalf("❌ Failed to verify admin role after granting: %v", err)
	}
	if hasAdmin {
		log.Printf("✅ Admin privileges granted successfully to: %s", email)
	} else {
		log.Fatalf("❌ Failed to grant admin privileges to user")
	}
}

func grantAdminRole(
	ctx context.Context,
	userService *service.UserService,
	roleService *service.RoleService,
	userID uuid.UUID,
) {
	// Get or create admin role
	adminRole, err := roleService.GetByName(ctx, "admin")
	if err != nil {
		log.Printf("🔧 Admin role not found, creating it...")

		// Create admin role with all permissions
		adminRole = &domain.Role{
			Name:        "admin",
			Permissions: []string{"*"},
		}

		adminRole, err = roleService.Create(ctx, *adminRole)
		if err != nil {
			log.Fatalf("❌ Failed to create admin role: %v", err)
		}
		log.Printf("✅ Admin role created with ID: %s", adminRole.ID)
	}

	// Assign admin role to user
	err = userService.UserRepo.AddRole(ctx, userID, adminRole.ID)
	if err != nil {
		log.Fatalf("❌ Failed to assign admin role to user: %v", err)
	}
}

func revokeAdmin(ctx context.Context, userService *service.UserService, roleService *service.RoleService, email string) {
	if email == "" {
		log.Fatal("❌ Email is required for revoke-admin action")
	}

	user, err := userService.UserRepo.GetByEmail(ctx, email)
	if err != nil {
		log.Fatalf("❌ User not found: %s", email)
	}

	log.Printf("🔧 Revoking admin privileges from: %s", email)

	// Check if user has admin role
	hasAdmin, err := userService.UserRepo.HasRole(ctx, user.ID, "admin")
	if err != nil {
		log.Fatalf("❌ Failed to check existing roles: %v", err)
	}

	if !hasAdmin && !force {
		log.Fatalf("❌ User does not have admin privileges: %s\nUse --force to proceed anyway", email)
	}

	if !hasAdmin {
		log.Printf("⚠️  User does not have admin privileges, but proceeding due to --force flag")
	}

	// Get admin role
	adminRole, err := roleService.GetByName(ctx, "admin")
	if err != nil {
		log.Fatalf("❌ Admin role not found: %v", err)
	}

	// Remove admin role from user
	err = userService.UserRepo.RemoveRole(ctx, user.ID, adminRole.ID)
	if err != nil {
		log.Fatalf("❌ Failed to revoke admin role: %v", err)
	}

	// Verify
	hasAdmin, err = userService.UserRepo.HasRole(ctx, user.ID, "admin")
	if err != nil {
		log.Fatalf("❌ Failed to verify admin role after revocation: %v", err)
	}
	if !hasAdmin {
		log.Printf("✅ Admin privileges revoked successfully from: %s", email)
	} else {
		log.Fatalf("❌ Failed to revoke admin privileges from user")
	}
}

func listAdmins(ctx context.Context, userRepo repository.UserRepository) {
	// Get all users with admin role
	var users []domain.User
	err := userRepo.WithRole(ctx, "admin", &users)
	if err != nil {
		log.Fatalf("❌ Failed to list admin users: %v", err)
	}

	if len(users) == 0 {
		log.Println("ℹ️  No admin users found")
		return
	}

	log.Println("👑 Admin Users:")
	log.Println(strings.Repeat("═", 60))
	for i, user := range users {
		log.Printf(" %d. 📧 %s", i+1, user.Email)
		log.Printf("    ✅ Verified: %v | ✅ Active: %v", user.IsVerified, user.IsActive)
		log.Printf("    🕒 Created: %s", user.CreatedAt.Format("2006-01-02 15:04"))

		// Get role names
		var roleNames []string
		// Reload user with roles to get role names
		userWithRoles, err := userRepo.GetWithRoles(ctx, user.ID)
		if err == nil {
			for _, role := range userWithRoles.Roles {
				roleNames = append(roleNames, role.Name)
			}
		}

		rolesStr := "Unknown"
		if len(roleNames) > 0 {
			rolesStr = strings.Join(roleNames, ", ")
		}

		log.Printf("    📋 Roles: %s", rolesStr)

		if i < len(users)-1 {
			log.Println(strings.Repeat("─", 60))
		}
	}
	log.Println(strings.Repeat("═", 60))
	log.Printf("📊 Total admin users: %d", len(users))
}

func initRoles(ctx context.Context, roleService *service.RoleService, configRoles domain.Roles) {
	log.Println("🔧 Initializing roles from configuration...")

	createdCount := 0
	updatedCount := 0
	skippedCount := 0

	for roleName, roleConfig := range configRoles {
		log.Printf("  Processing role: %s", roleName)

		// Check if role exists
		existingRole, err := roleService.GetByName(ctx, roleName)

		if err == nil && existingRole != nil {
			// Role exists, check if permissions match
			if permissionsMatch(existingRole.Permissions, roleConfig.Permissions) {
				log.Printf("    ✅ Role '%s' already exists with matching permissions", roleName)
				skippedCount++
				continue
			}

			if !force {
				log.Printf("    ⚠️  Role '%s' exists but permissions don't match. Use --force to update.", roleName)
				continue
			}

			// Update permissions
			existingRole.Permissions = roleConfig.Permissions
			err := roleService.Save(ctx, *existingRole)
			if err != nil {
				log.Printf("    ❌ Failed to update role '%s': %v", roleName, err)
				continue
			}
			log.Printf("    ✅ Updated permissions for role '%s'", roleName)
			updatedCount++
		} else {
			// Create new role
			newRole := domain.Role{
				Name:        roleName,
				Permissions: roleConfig.Permissions,
			}

			createdRole, err := roleService.Create(ctx, newRole)
			if err != nil {
				log.Printf("    ❌ Failed to create role '%s': %v", roleName, err)
				continue
			}
			log.Printf("    ✅ Created role '%s' with ID: %s", roleName, createdRole.ID)
			createdCount++
		}
	}

	log.Println(strings.Repeat("─", 60))
	log.Printf("✅ Role initialization completed:")
	log.Printf("   ➕ Created: %d roles", createdCount)
	log.Printf("   🔄 Updated: %d roles", updatedCount)
	log.Printf("   ➖ Skipped: %d roles", skippedCount)
}

func permissionsMatch(existing, config []string) bool {
	if len(existing) != len(config) {
		return false
	}

	existingMap := make(map[string]bool)
	for _, p := range existing {
		existingMap[p] = true
	}

	for _, p := range config {
		if !existingMap[p] {
			return false
		}
	}

	return true
}
