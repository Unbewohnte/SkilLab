package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/mail"
	"time"

	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/pkg/email"
	"Unbewohnte/SkilLab/internal/pkg/jwt"
	"Unbewohnte/SkilLab/internal/repository"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	UserRepo         repository.UserRepository
	RoleRepo         repository.RoleRepository
	TokenManager     *jwt.TokenManager
	VerificationRepo repository.VerificationRepository
	EmailService     *email.Service
	EmailConfig      domain.EmailConfig
}

// Update the NewUserService function
func NewUserService(
	UserRepo repository.UserRepository,
	roleRepo repository.RoleRepository,
	tm *jwt.TokenManager,
	verificationRepo repository.VerificationRepository,
	emailService *email.Service,
	emailConfig domain.EmailConfig,
) *UserService {
	return &UserService{
		UserRepo:         UserRepo,
		RoleRepo:         roleRepo,
		TokenManager:     tm,
		VerificationRepo: verificationRepo,
		EmailService:     emailService,
		EmailConfig:      emailConfig,
	}
}

func (s *UserService) Register(ctx context.Context, req *domain.RegisterRequest) (*domain.User, error) {
	log.Printf("Starting registration for email: %s", req.Email)

	// Check if user already exists
	existingUser, err := s.UserRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		log.Printf("Error checking existing user: %v", err)
		return nil, err
	}
	if existingUser != nil {
		log.Printf("User already exists: %s", req.Email)
		return nil, domain.ErrUserAlreadyExists
	}

	log.Printf("No existing user found, creating new user: %s", req.Email)

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("Error hashing password: %v", err)
		return nil, err
	}

	if _, err := mail.ParseAddress(req.Email); err != nil {
		log.Printf("Invalid email format: %s", req.Email)
		return nil, err
	}

	user := &domain.User{
		ID:           uuid.New(),
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
		IsActive:     false,
		IsVerified:   false,
		IsPremium:    false,
	}

	log.Printf("Creating user in database: %s", user.Email)
	if user, err = s.UserRepo.Create(ctx, *user); err != nil {
		log.Printf("Error creating user: %v", err)
		return nil, err
	}

	// Assign member role
	log.Printf("Assigning member role to user: %s", user.ID)
	memberRole, err := s.RoleRepo.GetByName(ctx, "member")
	if err != nil {
		log.Printf("Error getting member role: %v", err)
		return nil, fmt.Errorf("failed to assign default role: %w", err)
	}

	if err := s.UserRepo.AddRole(ctx, user.ID, memberRole.ID); err != nil {
		log.Printf("Error adding role: %v", err)
		return nil, fmt.Errorf("failed to assign default role: %w", err)
	}

	// Generate verification token
	log.Printf("Generating verification token for user: %s", user.ID)
	verificationToken, err := s.GenerateVerificationToken(ctx, user.ID)
	if err != nil {
		log.Printf("Error generating verification token: %v", err)
		return nil, fmt.Errorf("failed to generate verification token: %w", err)
	}

	// Send verification email
	log.Printf("Sending verification email to: %s", user.Email)
	err = s.SendVerificationEmail(user.Email, verificationToken.Token)
	if err != nil {
		log.Printf("Error sending verification email: %v", err)
		return nil, fmt.Errorf("failed to send verification email: %w", err)
	}

	log.Printf("Registration completed successfully for: %s", user.Email)
	return user, nil
}

func (s *UserService) GenerateVerificationToken(ctx context.Context, userID uuid.UUID) (*domain.VerificationToken, error) {
	// Delete any existing tokens for this user
	if err := s.VerificationRepo.DeleteByUserID(ctx, userID); err != nil {
		return nil, err
	}

	// Generate a random token
	token := uuid.New().String()
	expiresAt := time.Now().Add(time.Duration(s.EmailConfig.VerificationTokenExpiry))

	verificationToken := &domain.VerificationToken{
		UserID:    userID,
		Token:     token,
		ExpiresAt: expiresAt,
	}

	if err := s.VerificationRepo.Create(ctx, verificationToken); err != nil {
		return nil, err
	}

	return verificationToken, nil
}

func (s *UserService) SendVerificationEmail(to, token string) error {
	data := map[string]interface{}{
		"username": to,
		"token":    token,
		"appName":  "SkilLab",
		"baseURL":  "http://localhost:8000/api/v1",
	}

	return s.EmailService.SendTemplate(to, email.EmailVerification, data)
}

func (s *UserService) VerifyEmail(ctx context.Context, token string) error {
	verificationToken, err := s.VerificationRepo.GetByToken(ctx, token)
	if err != nil {
		return domain.ErrInvalidVerificationToken
	}

	// Check if token is expired
	if time.Now().After(verificationToken.ExpiresAt) {
		s.VerificationRepo.Delete(ctx, verificationToken.ID)
		return domain.ErrVerificationTokenExpired
	}

	// Update user verification status
	user, err := s.UserRepo.GetByID(ctx, verificationToken.UserID)
	if err != nil {
		return err
	}

	user.IsVerified = true
	user.IsActive = true

	if _, err := s.UserRepo.Update(ctx, *user); err != nil {
		return err
	}

	// Delete the used token
	s.VerificationRepo.Delete(ctx, verificationToken.ID)

	return nil
}

func (s *UserService) ResendVerificationEmail(ctx context.Context, email string) error {
	user, err := s.UserRepo.GetByEmail(ctx, email)
	if err != nil {
		return err
	}

	if user.IsVerified {
		return domain.ErrUserAlreadyVerified
	}

	// Generate a new verification token
	verificationToken, err := s.GenerateVerificationToken(ctx, user.ID)
	if err != nil {
		return err
	}

	// Send verification email
	return s.SendVerificationEmail(user.Email, verificationToken.Token)
}

func (s *UserService) Login(ctx context.Context, req *domain.LoginRequest) (*domain.AuthToken, error) {
	user, err := s.UserRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	// Check if user is verified
	if !user.IsVerified {
		return nil, domain.ErrUserNotVerified
	}

	return s.TokenManager.GenerateTokens(user)
}

func (s *UserService) RefreshToken(ctx context.Context, refreshToken string) (*domain.AuthToken, error) {
	return s.TokenManager.RefreshTokens(refreshToken)
}

func (s *UserService) VerifyPassword(hashedPassword, plainPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword))
	return err == nil
}

func (s *UserService) HashPassword(plainPassword string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedBytes), nil
}

func (s *UserService) GetUserStatistics(ctx context.Context, userID uuid.UUID) (*domain.UserStatistics, error) {
	coursesCreated, err := s.UserRepo.CountCoursesCreated(ctx, userID)
	if err != nil {
		return nil, err
	}

	partsCompleted, err := s.UserRepo.CountPartsCompleted(ctx, userID)
	if err != nil {
		return nil, err
	}

	submissionsCount, err := s.UserRepo.CountSubmissions(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &domain.UserStatistics{
		CoursesCreated:   coursesCreated,
		PartsCompleted:   partsCompleted,
		SubmissionsCount: submissionsCount,
	}, nil
}

func (s *UserService) CleanupUnverifiedAccounts(ctx context.Context, olderThan time.Duration) error {
	cutoffTime := time.Now().Add(-olderThan)

	// Get unverified accounts older than the cutoff
	users, err := s.UserRepo.GetUnverifiedAccountsOlderThan(ctx, cutoffTime)
	if err != nil {
		return fmt.Errorf("failed to get unverified accounts: %w", err)
	}

	if len(users) == 0 {
		log.Printf("No unverified accounts older than %v to clean up", olderThan)
		return nil
	}

	// Collect user IDs for token cleanup
	userIDs := make([]uuid.UUID, len(users))
	for i, user := range users {
		userIDs[i] = user.ID
	}

	// Delete associated verification tokens
	if err := s.VerificationRepo.DeleteByUserIDs(ctx, userIDs); err != nil {
		log.Printf("Failed to delete verification tokens: %v", err)
		// Continue with user deletion anyway
	}

	// Delete the user accounts
	deletedCount, err := s.UserRepo.DeleteUnverifiedAccountsOlderThan(ctx, cutoffTime)
	if err != nil {
		return fmt.Errorf("failed to delete unverified accounts: %w", err)
	}

	log.Printf("Cleaned up %d unverified accounts older than %v", deletedCount, olderThan)
	return nil
}

func (s *UserService) CleanupExpiredVerificationTokens(ctx context.Context) error {
	cutoffTime := time.Now()

	deletedCount, err := s.VerificationRepo.DeleteExpiredTokens(ctx, cutoffTime)
	if err != nil {
		return fmt.Errorf("failed to delete expired verification tokens: %w", err)
	}

	log.Printf("Cleaned up %d expired verification tokens", deletedCount)
	return nil
}

func (s *UserService) GetAllUsers(ctx context.Context) ([]domain.User, error) {
	return s.UserRepo.GetAllUsers(ctx)
}

func (s *UserService) SetUserRoles(ctx context.Context, userID uuid.UUID, roleIDs []uuid.UUID) error {
	// First clear all existing roles
	if err := s.UserRepo.ClearUserRoles(ctx, userID); err != nil {
		return err
	}

	// Then add the new roles
	for _, roleID := range roleIDs {
		if err := s.UserRepo.AddRole(ctx, userID, roleID); err != nil {
			return err
		}
	}
	return nil
}

func (s *UserService) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return s.UserRepo.GetByID(ctx, id)
}

func (s *UserService) GetWithRoles(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return s.UserRepo.GetWithRoles(ctx, id)
}

func (s *UserService) UpdateUser(ctx context.Context, user domain.User) (*domain.User, error) {
	return s.UserRepo.Update(ctx, user)
}
