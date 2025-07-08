package repository

import (
	"Unbewohnte/SkilLab/internal/domain"
	"context"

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
		// First create the submission
		if err := tx.Create(submission).Error; err != nil {
			return err
		}

		// Then add test results if they exist
		if len(submission.TestResults) > 0 {
			// First delete any existing test results for this submission
			if err := tx.Where("submission_id = ?", submission.ID).
				Delete(&domain.TestResult{}).Error; err != nil {
				return err
			}

			// Set submission ID for all test results
			for i := range submission.TestResults {
				submission.TestResults[i].SubmissionID = submission.ID
			}

			// Create test results in batches
			if err := tx.CreateInBatches(submission.TestResults, 100).Error; err != nil {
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
	return submissions, err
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
	return submissions, err
}

func (r *submissionRepository) UpdateStatus(
	ctx context.Context,
	id uuid.UUID,
	status domain.SubmissionStatus,
) error {
	return r.db.WithContext(ctx).
		Model(&domain.Submission{}).
		Where("id = ?", id).
		Update("status", status).Error
}

func (r *submissionRepository) AddTestResults(
	ctx context.Context,
	submissionID uuid.UUID,
	results []domain.TestResult,
) error {
	for i := range results {
		results[i].SubmissionID = submissionID
	}
	return r.db.WithContext(ctx).CreateInBatches(results, 100).Error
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
