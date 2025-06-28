package repository

import (
	"Unbewohnte/SkilLab/internal/domain"
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SubmissionRepository interface {
	Create(ctx context.Context, submission *domain.Submission) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Submission, error)
	GetByUserAndPart(ctx context.Context, userID, partID uuid.UUID, limit int) ([]domain.Submission, error)
	GetRecentByPart(ctx context.Context, partID uuid.UUID, limit int) ([]domain.Submission, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.SubmissionStatus) error
	AddTestResults(ctx context.Context, submissionID uuid.UUID, results []domain.TestResult) error
	CountUserSubmissions(ctx context.Context, userID, partID uuid.UUID) (int64, error)
}

type submissionRepository struct {
	db *gorm.DB
}

func NewSubmissionRepository(db *gorm.DB) SubmissionRepository {
	return &submissionRepository{db: db}
}

func (r *submissionRepository) Create(ctx context.Context, submission *domain.Submission) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Create the submission
		if err := tx.Create(submission).Error; err != nil {
			return err
		}

		// Add test results
		for i := range submission.TestResults {
			submission.TestResults[i].SubmissionID = submission.ID
			if err := tx.Create(&submission.TestResults[i]).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *submissionRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Submission, error) {
	var submission domain.Submission
	err := r.db.WithContext(ctx).
		Preload("TestResults").
		First(&submission, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &submission, nil
}

func (r *submissionRepository) GetByUserAndPart(
	ctx context.Context,
	userID, partID uuid.UUID,
	limit int,
) ([]domain.Submission, error) {
	var submissions []domain.Submission
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND part_id = ?", userID, partID).
		Order("created_at DESC").
		Limit(limit).
		Find(&submissions).Error
	if err != nil {
		return nil, err
	}
	return submissions, nil
}

func (r *submissionRepository) GetRecentByPart(
	ctx context.Context,
	partID uuid.UUID,
	limit int,
) ([]domain.Submission, error) {
	var submissions []domain.Submission
	err := r.db.WithContext(ctx).
		Where("part_id = ?", partID).
		Order("created_at DESC").
		Limit(limit).
		Find(&submissions).Error
	if err != nil {
		return nil, err
	}
	return submissions, nil
}

func (r *submissionRepository) UpdateStatus(
	ctx context.Context,
	id uuid.UUID,
	status domain.SubmissionStatus,
) error {
	return r.db.WithContext(ctx).
		Model(&domain.Submission{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": time.Now(),
		}).Error
}

func (r *submissionRepository) AddTestResults(
	ctx context.Context,
	submissionID uuid.UUID,
	results []domain.TestResult,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Update submission status
		if err := tx.Model(&domain.Submission{}).
			Where("id = ?", submissionID).
			Updates(map[string]interface{}{
				"status":     domain.StatusCompleted,
				"updated_at": time.Now(),
			}).Error; err != nil {
			return err
		}

		// Create test results with submission ID
		for i := range results {
			results[i].SubmissionID = submissionID
			if err := tx.Create(&results[i]).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *submissionRepository) CountUserSubmissions(
	ctx context.Context,
	userID, partID uuid.UUID,
) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&domain.Submission{}).
		Where("user_id = ? AND part_id = ?", userID, partID).
		Count(&count).Error
	return count, err
}
