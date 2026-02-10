package repository

import (
	"Unbewohnte/SkilLab/internal/domain"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRepository interface {
	Create(ctx context.Context, user domain.User) (*domain.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	Update(ctx context.Context, user domain.User) (*domain.User, error)
	Delete(ctx context.Context, id uuid.UUID) error
	AddRole(ctx context.Context, userID uuid.UUID, roleID uuid.UUID) error
	RemoveRole(ctx context.Context, userID uuid.UUID, roleID uuid.UUID) error
	HasRole(ctx context.Context, userID uuid.UUID, roleName string) (bool, error)
	GetWithRoles(ctx context.Context, userID uuid.UUID) (*domain.User, error)
	UpdatePassword(ctx context.Context, id uuid.UUID, newHash string) error
	UpdateEmail(ctx context.Context, id uuid.UUID, newEmail string) error
	CountCoursesCreated(ctx context.Context, userID uuid.UUID) (int64, error)
	CountPartsCompleted(ctx context.Context, userID uuid.UUID) (int64, error)
	CountSubmissions(ctx context.Context, userID uuid.UUID) (int64, error)
	GetUnverifiedAccountsOlderThan(ctx context.Context, cutoffTime time.Time) ([]domain.User, error)
	DeleteUnverifiedAccountsOlderThan(ctx context.Context, cutoffTime time.Time) (int64, error)
	GetAllUsers(ctx context.Context) ([]domain.User, error)
	ClearUserRoles(ctx context.Context, userID uuid.UUID) error
	WithRole(ctx context.Context, roleName string, users *[]domain.User) error
	GetByUsername(ctx context.Context, username string) (*domain.User, error)
	UsernameExists(ctx context.Context, username string) (bool, error)
	GetUsersWithoutUsernames(ctx context.Context) ([]domain.User, error)
	SavePasswordResetToken(ctx context.Context, userID uuid.UUID, token string, expiresAt time.Time) error
	GetPasswordResetToken(ctx context.Context, token string) (*domain.PasswordResetToken, error)
	InvalidatePasswordResetToken(ctx context.Context, token string) error
	CleanupExpiredResetTokens(ctx context.Context) error
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user domain.User) (*domain.User, error) {
	// Auto-set timestamps if not provided
	if user.CreatedAt.IsZero() {
		user.CreatedAt = time.Now()
	}
	if user.UpdatedAt.IsZero() {
		user.UpdatedAt = time.Now()
	}

	err := r.db.WithContext(ctx).Create(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetWithRoles(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	var user domain.User
	err := r.db.WithContext(ctx).Preload("Roles").First(&user, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	var user domain.User
	err := r.db.WithContext(ctx).Preload("Roles").First(&user, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	err := r.db.WithContext(ctx).Preload("Roles").Where("email = ?", email).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // Return nil, nil when not found
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) Update(ctx context.Context, user domain.User) (*domain.User, error) {
	user.UpdatedAt = time.Now()
	err := r.db.WithContext(ctx).Save(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) AddRole(ctx context.Context, userID uuid.UUID, roleID uuid.UUID) error {
	// Check if user exists
	var user domain.User
	if err := r.db.WithContext(ctx).First(&user, "id = ?", userID).Error; err != nil {
		return errors.New("user not found")
	}

	// Check if role exists
	var role domain.Role
	if err := r.db.WithContext(ctx).First(&role, "id = ?", roleID).Error; err != nil {
		return errors.New("role not found")
	}

	// Add association
	return r.db.WithContext(ctx).Model(&user).Association("Roles").Append(&role)
}

func (r *userRepository) RemoveRole(ctx context.Context, userID uuid.UUID, roleID uuid.UUID) error {
	// Check if user exists
	var user domain.User
	if err := r.db.WithContext(ctx).First(&user, "id = ?", userID).Error; err != nil {
		return errors.New("user not found")
	}

	// Check if role exists
	var role domain.Role
	if err := r.db.WithContext(ctx).First(&role, "id = ?", roleID).Error; err != nil {
		return errors.New("role not found")
	}

	// Remove association
	return r.db.WithContext(ctx).Model(&user).Association("Roles").Delete(&role)
}

func (r *userRepository) HasRole(ctx context.Context, userID uuid.UUID, roleName string) (bool, error) {
	var user domain.User
	err := r.db.WithContext(ctx).Preload("Roles").First(&user, "id = ?", userID).Error
	if err != nil {
		return false, err
	}

	for _, role := range user.Roles {
		if role.Name == roleName {
			return true, nil
		}
	}
	return false, nil
}

func (r *userRepository) UpdatePassword(ctx context.Context, id uuid.UUID, newHash string) error {
	return r.db.WithContext(ctx).
		Model(&domain.User{}).
		Where("id = ?", id).
		Update("password_hash", newHash).
		Update("updated_at", time.Now()).
		Error
}

func (r *userRepository) UpdateEmail(ctx context.Context, id uuid.UUID, newEmail string) error {
	return r.db.WithContext(ctx).
		Model(&domain.User{}).
		Where("id = ?", id).
		Update("email", newEmail).
		Update("updated_at", time.Now()).
		Error
}

func (r *userRepository) Delete(ctx context.Context, id uuid.UUID) error {
	// Start a transaction
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// First remove all role associations
		if err := tx.Model(&domain.User{ID: id}).
			Association("Roles").
			Clear(); err != nil {
			return fmt.Errorf("failed to clear user roles: %w", err)
		}

		// Then delete the user
		result := tx.Delete(&domain.User{}, "id = ?", id)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errors.New("user not found")
		}
		return nil
	})
}

func (r *userRepository) CountCoursesCreated(ctx context.Context, userID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&domain.Course{}).
		Where("creator_id = ?", userID).
		Count(&count).Error
	return count, err
}

func (r *userRepository) CountPartsCompleted(ctx context.Context, userID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&domain.Completion{}).
		Where("user_id = ?", userID).
		Count(&count).Error
	return count, err
}

func (r *userRepository) CountSubmissions(ctx context.Context, userID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&domain.Submission{}).
		Where("user_id = ?", userID).
		Count(&count).Error
	return count, err
}

func (r *userRepository) CountEnrollments(ctx context.Context, userID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&domain.Enrollment{}).
		Where("user_id = ? AND status = ?", userID, domain.EnrollmentActive).
		Count(&count).Error
	return count, err
}

func (r *userRepository) GetUnverifiedAccountsOlderThan(ctx context.Context, cutoffTime time.Time) ([]domain.User, error) {
	var users []domain.User
	err := r.db.WithContext(ctx).
		Where("is_verified = ? AND created_at < ?", false, cutoffTime).
		Find(&users).Error
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (r *userRepository) DeleteUnverifiedAccountsOlderThan(ctx context.Context, cutoffTime time.Time) (int64, error) {
	result := r.db.WithContext(ctx).
		Where("is_verified = ? AND created_at < ?", false, cutoffTime).
		Delete(&domain.User{})

	if result.Error != nil {
		return 0, result.Error
	}
	return result.RowsAffected, nil
}

func (r *userRepository) GetAllUsers(ctx context.Context) ([]domain.User, error) {
	var users []domain.User
	err := r.db.WithContext(ctx).Preload("Roles").Find(&users).Error
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (r *userRepository) ClearUserRoles(ctx context.Context, userID uuid.UUID) error {
	// This will clear all role associations for a user
	return r.db.WithContext(ctx).Model(&domain.User{ID: userID}).Association("Roles").Clear()
}

// WithRole gets all users who have a specific role
func (r *userRepository) WithRole(ctx context.Context, roleName string, users *[]domain.User) error {
	return r.db.WithContext(ctx).
		Preload("Roles").
		Joins("JOIN user_roles ur ON ur.user_id = users.id").
		Joins("JOIN roles r ON r.id = ur.role_id").
		Where("r.name = ?", roleName).
		Find(users).Error
}

func (r *userRepository) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	var user domain.User
	err := r.db.WithContext(ctx).Preload("Roles").Where("LOWER(username) = LOWER(?)", username).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) UsernameExists(ctx context.Context, username string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&domain.User{}).
		Where("LOWER(username) = LOWER(?)", username).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *userRepository) GetUsersWithoutUsernames(ctx context.Context) ([]domain.User, error) {
	var users []domain.User
	err := r.db.WithContext(ctx).
		Where("username IS NULL").
		Find(&users).Error
	if err != nil {
		return nil, err
	}
	return users, nil
}

// SavePasswordResetToken saves a new password reset token
func (r *userRepository) SavePasswordResetToken(ctx context.Context, userID uuid.UUID, token string, expiresAt time.Time) error {
	resetToken := domain.PasswordResetToken{
		UserID:    userID,
		Token:     token,
		ExpiresAt: expiresAt,
		Used:      false,
	}
	return r.db.WithContext(ctx).Create(&resetToken).Error
}

// GetPasswordResetToken retrieves and validates a reset token
func (r *userRepository) GetPasswordResetToken(ctx context.Context, token string) (*domain.PasswordResetToken, error) {
	var resetToken domain.PasswordResetToken
	err := r.db.WithContext(ctx).
		Where("token = ? AND used = false", token).
		First(&resetToken).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrInvalidResetToken
		}
		return nil, err
	}

	// Check if token is expired
	if time.Now().After(resetToken.ExpiresAt) {
		return nil, domain.ErrResetTokenExpired
	}

	return &resetToken, nil
}

// InvalidatePasswordResetToken marks a token as used
func (r *userRepository) InvalidatePasswordResetToken(ctx context.Context, token string) error {
	return r.db.WithContext(ctx).
		Model(&domain.PasswordResetToken{}).
		Where("token = ?", token).
		Update("used", true).Error
}

// CleanupExpiredResetTokens removes expired tokens (optional cleanup)
func (r *userRepository) CleanupExpiredResetTokens(ctx context.Context) error {
	return r.db.WithContext(ctx).
		Where("expires_at < ? AND used = false", time.Now()).
		Delete(&domain.PasswordResetToken{}).Error
}
