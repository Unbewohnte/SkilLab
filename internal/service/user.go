package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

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
	// PublicURL is the externally reachable origin of the deployment. It is
	// used to build absolute links inside outgoing emails.
	PublicURL string
}

func NewUserService(
	UserRepo repository.UserRepository,
	roleRepo repository.RoleRepository,
	tm *jwt.TokenManager,
	verificationRepo repository.VerificationRepository,
	emailService *email.Service,
	emailConfig domain.EmailConfig,
	publicURL string,
) *UserService {
	return &UserService{
		UserRepo:         UserRepo,
		RoleRepo:         roleRepo,
		TokenManager:     tm,
		VerificationRepo: verificationRepo,
		EmailService:     emailService,
		EmailConfig:      emailConfig,
		PublicURL:        strings.TrimRight(publicURL, "/"),
	}
}

var reservedUsernames = map[string]bool{
	"admin":     true,
	"moderator": true,
	"system":    true,
	"support":   true,
	"api":       true,
	"auth":      true,
	"login":     true,
	"register":  true,
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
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

	hashedPassword, err := hashPassword(req.Password)
	if err != nil {
		log.Printf("Error hashing password: %v", err)
		return nil, err
	}

	if _, err := mail.ParseAddress(req.Email); err != nil {
		log.Printf("Invalid email format: %s", req.Email)
		return nil, err
	}

	var username *string
	if req.Username != nil && *req.Username != "" {
		// Validate provided username
		if err := s.ValidateUsername(*req.Username); err != nil {
			log.Printf("Invalid username format: %s", *req.Username)
			return nil, err
		}

		// Check if username is available
		available, err := s.IsUsernameAvailable(ctx, *req.Username)
		if err != nil {
			log.Printf("Error checking username availability: %v", err)
			return nil, err
		}
		if !available {
			log.Printf("Username already taken: %s", *req.Username)
			return nil, domain.ErrUsernameTaken
		}

		username = req.Username
	} else {
		// Generate username from email
		generated := s.GenerateDefaultUsername(req.Email)
		uniqueUsername, err := s.GenerateUniqueUsername(ctx, generated)
		if err != nil {
			log.Printf("Error generating unique username: %v", err)
			return nil, err
		}

		username = &uniqueUsername
		log.Printf("Generated username for user: %s", *username)
	}

	user := &domain.User{
		ID:           uuid.New(),
		Email:        req.Email,
		Username:     username,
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

	log.Printf("Registration completed successfully for: %s with username: %s", user.Email, *user.Username)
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
		"baseURL":  s.PublicURL,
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

func (s *UserService) GenerateDefaultUsername(email string) string {
	base := strings.Split(strings.ToLower(email), "@")[0]

	// Sanitize to keep only allowed characters but preserve Unicode letters
	var sanitized strings.Builder
	for _, r := range base {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || r == '_' || r == '-' {
			sanitized.WriteRune(r)
		} else if r == '.' || r == '+' {
			sanitized.WriteRune('_')
		}
	}

	cleanName := sanitized.String()
	if cleanName == "" || utf8.RuneCountInString(cleanName) < domain.MinUsernameLength {
		cleanName = "user_" + cleanName
	}

	return cleanName
}

func (s *UserService) NormalizeUsername(username string) string {
	// Trim whitespace and normalize spaces
	trimmed := strings.TrimSpace(username)
	normalized := regexp.MustCompile(`\s+`).ReplaceAllString(trimmed, " ")
	return normalized
}

func (s *UserService) ValidateUsername(username string) error {
	// Trim whitespace from both ends
	username = strings.TrimSpace(username)

	// Check length using runes for Unicode support
	runeCount := utf8.RuneCountInString(username)
	if runeCount < domain.MinUsernameLength || runeCount > domain.MaxUsernameLength {
		return domain.ErrInvalidUsername
	}

	// Normalize spaces: replace multiple consecutive spaces with single space
	username = regexp.MustCompile(`\s+`).ReplaceAllString(username, " ")

	// Check for reserved usernames (case-insensitive)
	lowerUsername := strings.ToLower(username)
	if reserved, exists := reservedUsernames[lowerUsername]; exists && reserved {
		return domain.ErrReservedUsername
	}

	// Allow Unicode letters, numbers, underscores, hyphens, AND SPACES
	if !regexp.MustCompile(`^[\p{L}\p{N}_\- ]+$`).MatchString(username) {
		return domain.ErrInvalidUsername
	}

	// Prevent usernames that are just spaces
	if strings.TrimSpace(username) == "" {
		return domain.ErrInvalidUsername
	}

	// Prevent usernames with leading/trailing spaces after normalization
	if username != strings.TrimSpace(username) {
		return domain.ErrInvalidUsername
	}

	return nil
}

func (s *UserService) IsUsernameAvailable(ctx context.Context, username string) (bool, error) {
	// Normalize username before checking
	normalizedUsername := s.NormalizeUsername(username)

	// First validate the username format
	if err := s.ValidateUsername(normalizedUsername); err != nil {
		return false, err
	}

	// Check if username exists in database
	exists, err := s.UserRepo.UsernameExists(ctx, normalizedUsername)
	if err != nil {
		return false, err
	}

	// Username is available if it does NOT exist in database
	return !exists, nil
}

func (s *UserService) GenerateUniqueUsername(ctx context.Context, baseUsername string) (string, error) {
	// Sanitize the base username
	baseUsername = regexp.MustCompile(`[^\p{L}\p{N}_\-]`).ReplaceAllString(baseUsername, "_")

	// Ensure minimum length
	if utf8.RuneCountInString(baseUsername) < domain.MinUsernameLength {
		baseUsername = "user_" + baseUsername
	}

	// Trim to max length if needed
	if utf8.RuneCountInString(baseUsername) > domain.MaxUsernameLength {
		runes := []rune(baseUsername)
		baseUsername = string(runes[:domain.MaxUsernameLength])
	}

	username := baseUsername
	counter := 1
	for {
		available, err := s.UserRepo.UsernameExists(ctx, username)
		if err != nil {
			return "", err
		}
		if !available {
			break
		}
		counter++

		// Create suffix that fits within max length
		suffix := "_" + strconv.Itoa(counter)
		maxBaseLength := domain.MaxUsernameLength - utf8.RuneCountInString(suffix)
		if maxBaseLength < domain.MinUsernameLength {
			maxBaseLength = domain.MinUsernameLength
		}

		baseRunes := []rune(baseUsername)
		if len(baseRunes) > maxBaseLength {
			baseUsername = string(baseRunes[:maxBaseLength])
		}

		username = baseUsername + suffix

		// Fail-safe to prevent infinite loops
		if counter > 1000 {
			return "", errors.New("failed to generate unique username")
		}
	}

	return username, nil
}

func (s *UserService) SetUsername(ctx context.Context, userID uuid.UUID, newUsername string) error {
	// Normalize username first
	normalizedUsername := s.NormalizeUsername(newUsername)

	// Validate normalized username
	if err := s.ValidateUsername(normalizedUsername); err != nil {
		return err
	}

	// Check if username is available
	available, err := s.IsUsernameAvailable(ctx, normalizedUsername)
	if err != nil {
		return err
	}
	if !available {
		return domain.ErrUsernameTaken
	}

	// Get user
	user, err := s.UserRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	// Update username with normalized version
	usernamePtr := &normalizedUsername
	user.Username = usernamePtr

	// Save changes
	_, err = s.UserRepo.Update(ctx, *user)
	return err
}

func (s *UserService) GenerateUsernamesForExistingUsers(ctx context.Context) error {
	// Get all users without usernames through repository method
	users, err := s.UserRepo.GetUsersWithoutUsernames(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch users without usernames: %w", err)
	}

	log.Printf("Found %d users without usernames. Generating usernames...", len(users))

	for _, user := range users {
		generated := s.GenerateDefaultUsername(user.Email)
		uniqueUsername, err := s.GenerateUniqueUsername(ctx, generated)
		if err != nil {
			log.Printf("Error generating unique username for user %s: %v", user.Email, err)
			continue
		}

		// Update the user's username
		usernamePtr := &uniqueUsername
		updatedUser := user
		updatedUser.Username = usernamePtr

		// Save changes using repository method
		_, err = s.UserRepo.Update(ctx, updatedUser)
		if err != nil {
			log.Printf("Error updating username for user %s: %v", user.Email, err)
			continue
		}

		log.Printf("Generated username %s for user %s", uniqueUsername, user.Email)
	}

	log.Printf("Completed generating usernames for existing users")
	return nil
}

// RequestPasswordReset handles the password reset request
func (s *UserService) RequestPasswordReset(ctx context.Context, address string) error {
	// Get user by email
	user, err := s.UserRepo.GetByEmail(ctx, address)
	if err != nil || user == nil {
		// Don't reveal if user exists - always return success for security
		return nil
	}

	// Check if email is verified (using IsVerified field)
	if !user.IsVerified {
		return domain.ErrUserNotVerified
	}

	// Generate reset token (1 hour expiry)
	token, err := s.TokenManager.GeneratePasswordResetToken(user.ID)
	if err != nil {
		return fmt.Errorf("failed to generate reset token: %w", err)
	}

	// Save token to database
	expiresAt := time.Now().Add(1 * time.Hour)
	if err := s.UserRepo.SavePasswordResetToken(ctx, user.ID, token, expiresAt); err != nil {
		return fmt.Errorf("failed to save reset token: %w", err)
	}

	// Send password reset email
	if s.EmailService != nil {
		err = s.EmailService.SendTemplate(address, email.PasswordReset, map[string]interface{}{
			"username": user.Username,
			"token":    token,
			"appName":  "SkilLab",
			"baseURL":  s.PublicURL,
		})

		if err != nil {
			log.Printf("Failed to send password reset email: %v", err)
			// Don't fail the request if email fails - token is still valid
		}
	}

	return nil
}

// ResetPassword handles the actual password reset
func (s *UserService) ResetPassword(ctx context.Context, token, newPassword string) error {
	// Verify the reset token
	userID, err := s.TokenManager.VerifyPasswordResetToken(token)
	if err != nil {
		if strings.Contains(err.Error(), "expired") || strings.Contains(err.Error(), "token is expired") {
			return domain.ErrResetTokenExpired
		}
		return domain.ErrInvalidResetToken
	}

	// Validate new password
	if len(newPassword) < 8 {
		return domain.ErrInvalidPassword
	}

	// Hash new password
	passwordHash, err := hashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// Update password in database
	if err := s.UserRepo.UpdatePassword(ctx, userID, passwordHash); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	// Invalidate the reset token
	if err := s.UserRepo.InvalidatePasswordResetToken(ctx, token); err != nil {
		log.Printf("Warning: Failed to invalidate reset token: %v", err)
		// Don't fail the operation if we can't invalidate the token
	}

	return nil
}
