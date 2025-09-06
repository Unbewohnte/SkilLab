package repository

import (
	"Unbewohnte/SkilLab/internal/domain"
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type VerificationRepository interface {
	Create(ctx context.Context, token *domain.VerificationToken) error
	GetByToken(ctx context.Context, token string) (*domain.VerificationToken, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) (*domain.VerificationToken, error)
	Delete(ctx context.Context, id uuid.UUID) error
	DeleteByUserID(ctx context.Context, userID uuid.UUID) error
	DeleteByUserIDs(ctx context.Context, userIDs []uuid.UUID) error
	DeleteExpiredTokens(ctx context.Context, cutoffTime time.Time) (int64, error)
}

type verificationRepository struct {
	db *gorm.DB
}

func NewVerificationRepository(db *gorm.DB) VerificationRepository {
	return &verificationRepository{db: db}
}

func (r *verificationRepository) Create(ctx context.Context, token *domain.VerificationToken) error {
	return r.db.WithContext(ctx).Create(token).Error
}

func (r *verificationRepository) GetByToken(ctx context.Context, token string) (*domain.VerificationToken, error) {
	var verificationToken domain.VerificationToken
	err := r.db.WithContext(ctx).Where("token = ?", token).First(&verificationToken).Error
	return &verificationToken, err
}

func (r *verificationRepository) GetByUserID(ctx context.Context, userID uuid.UUID) (*domain.VerificationToken, error) {
	var verificationToken domain.VerificationToken
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&verificationToken).Error
	return &verificationToken, err
}

func (r *verificationRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&domain.VerificationToken{}, id).Error
}

func (r *verificationRepository) DeleteByUserID(ctx context.Context, userID uuid.UUID) error {
	return r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&domain.VerificationToken{}).Error
}

func (r *verificationRepository) DeleteByUserIDs(ctx context.Context, userIDs []uuid.UUID) error {
	if len(userIDs) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).
		Where("user_id IN ?", userIDs).
		Delete(&domain.VerificationToken{}).Error
}

func (r *verificationRepository) DeleteExpiredTokens(ctx context.Context, cutoffTime time.Time) (int64, error) {
	result := r.db.WithContext(ctx).
		Where("expires_at < ?", cutoffTime).
		Delete(&domain.VerificationToken{})

	if result.Error != nil {
		return 0, result.Error
	}
	return result.RowsAffected, nil
}
