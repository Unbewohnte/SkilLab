package service

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/repository"
	"context"

	"github.com/google/uuid"
)

type SubmissionService struct {
	repo repository.SubmissionRepository
}

func NewSubmissionService(repo repository.SubmissionRepository) *SubmissionService {
	return &SubmissionService{repo: repo}
}

// func (s *SubmissionService) CreateSubmission(
// 	ctx context.Context,
// 	userID, partID uuid.UUID,
// 	language, code string,
// ) (*domain.Submission, error) {
// 	submission := &domain.Submission{
// 		UserID:   userID,
// 		PartID:   partID,
// 		Language: language,
// 		Code:     code,
// 		Status:   domain.StatusPending,
// 	}

// 	if err := s.repo.Create(ctx, submission); err != nil {
// 		return nil, err
// 	}

// 	return submission, nil
// }

func (s *SubmissionService) CreateSubmission(ctx context.Context, submission *domain.Submission) error {
	return s.repo.Create(ctx, submission)
}

func (s *SubmissionService) GetUserSubmissions(
	ctx context.Context,
	userID, partID uuid.UUID,
	limit int,
) ([]domain.Submission, error) {
	return s.repo.GetByUserAndPart(ctx, userID, partID, limit)
}

func (s *SubmissionService) GetSubmissionDetails(
	ctx context.Context,
	submissionID uuid.UUID,
) (*domain.Submission, error) {
	return s.repo.GetByID(ctx, submissionID)
}

func (s *SubmissionService) RecordTestResults(
	ctx context.Context,
	submissionID uuid.UUID,
	passed bool,
	execTime int64,
	memUsage int64,
	results []domain.TestResult,
) error {
	return s.repo.AddTestResults(ctx, submissionID, results)
}
