package repository

import (
	"Unbewohnte/SkilLab/internal/domain"
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CompletionRepository interface {
	Create(ctx context.Context, completion domain.Completion) (*domain.Completion, error)
	GetByUserAndPart(ctx context.Context, userID, partID uuid.UUID) (*domain.Completion, error)
	GetForUserInCourse(ctx context.Context, userID, courseID uuid.UUID) ([]domain.Completion, error)
	CountForUserInCourse(ctx context.Context, userID, courseID uuid.UUID) (int64, error)
}

type completionRepository struct {
	db *gorm.DB
}

func NewCompletionRepository(db *gorm.DB) CompletionRepository {
	return &completionRepository{db: db}
}

func (r *completionRepository) Create(ctx context.Context, completion domain.Completion) (*domain.Completion, error) {
	completion.CompletedAt = time.Now()
	err := r.db.WithContext(ctx).Create(&completion).Error
	if err != nil {
		return nil, err
	}
	return &completion, nil
}

func (r *completionRepository) GetByUserAndPart(ctx context.Context, userID, partID uuid.UUID) (*domain.Completion, error) {
	var completion domain.Completion
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND part_id = ?", userID, partID).
		First(&completion).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &completion, nil
}

func (r *completionRepository) GetForUserInCourse(ctx context.Context, userID, courseID uuid.UUID) ([]domain.Completion, error) {
	var completions []domain.Completion
	err := r.db.WithContext(ctx).
		Joins("JOIN parts ON completions.part_id = parts.id").
		Where("completions.user_id = ? AND parts.course_id = ?", userID, courseID).
		Find(&completions).Error
	if err != nil {
		return nil, err
	}
	return completions, nil
}

func (r *completionRepository) CountForUserInCourse(ctx context.Context, userID, courseID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&domain.Completion{}).
		Joins("JOIN parts ON completions.part_id = parts.id").
		Where("completions.user_id = ? AND parts.course_id = ?", userID, courseID).
		Count(&count).Error
	return count, err
}
