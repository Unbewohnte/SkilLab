package service

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/repository"
	"context"
	"time"

	"github.com/google/uuid"
)

type PartService struct {
	repo       repository.PartRepository
	userRepo   repository.UserRepository
	courseRepo repository.CourseRepository
	grader     GraderService
}

func NewPartService(
	repo repository.PartRepository,
	userRepo repository.UserRepository,
	courseRepo repository.CourseRepository,
	grader GraderService,
) *PartService {
	return &PartService{
		repo:       repo,
		userRepo:   userRepo,
		courseRepo: courseRepo,
		grader:     grader,
	}
}

func (s *PartService) GetPart(ctx context.Context, partID uuid.UUID) (*domain.Part, error) {
	return s.repo.GetByID(ctx, partID)
}

func (s *PartService) GetPartWithTestCases(ctx context.Context, partID uuid.UUID) (*domain.Part, error) {
	return s.repo.GetWithTestCases(ctx, partID)
}

func (s *PartService) DeletePart(ctx context.Context, partID uuid.UUID) error {
	return s.repo.Delete(ctx, partID)
}

func (s *PartService) GetCompletionStats(ctx context.Context, partID uuid.UUID) (*domain.CompletionStats, error) {
	return s.repo.GetCompletionStats(ctx, partID)
}

func (s *PartService) GetRecentCompletions(
	ctx context.Context,
	partID uuid.UUID,
	limit int,
) ([]domain.Completion, error) {
	return s.repo.GetRecentCompletions(ctx, partID, limit)
}

// func (s *PartService) SubmitSolution(
// 	ctx context.Context,
// 	userID,
// 	partID uuid.UUID,
// 	code string,
// ) (*domain.GradeResult, error) {
// 	// 1. Get test cases for the part
// 	part, err := s.repo.GetWithTestCases(ctx, partID)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// 2. Grade the solution
// 	result, err := s.grader.GradeSolution(ctx, code, part.TestCases)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// 3. If all tests passed, record completion
// 	if result.Passed {
// 		err = s.repo.RecordCompletion(ctx, userID, partID)
// 		if err != nil {
// 			// Log error but don't fail the request
// 			// Consider logging this error
// 		}
// 	}

// 	// 4. Save submission history
// 	// submission := domain.Submission{
// 	// 	UserID:    userID,
// 	// 	PartID:    partID,
// 	// 	Code:      code,
// 	// 	Score:     result.Score,
// 	// 	Passed:    result.Passed,
// 	// 	CreatedAt: time.Now(),
// 	// }
// 	// // Save submission to repository (implementation needed)

// 	return result, nil
// }

func (s *PartService) SubmitSolution(ctx context.Context, userID, partID uuid.UUID, code string) (*domain.GradeResult, error) {
	// 1. Get test cases for the part
	part, err := s.repo.GetWithTestCases(ctx, partID)
	if err != nil {
		return nil, err
	}

	// 2. Grade the solution
	result, err := s.grader.GradeSolution(ctx, code, part.TestCases)
	if err != nil {
		return nil, err
	}

	// 3. If all tests passed, record completion
	if result.Passed {
		err = s.repo.RecordCompletion(ctx, userID, partID)
		if err != nil {
			// Log error but don't fail the request
		}
	}

	return result, nil
}

func (s *PartService) UpdatePart(
	ctx context.Context,
	partID uuid.UUID,
	title string,
	content string,
	order int,
	testCases []domain.TestCase,
) error {
	// Update part details
	updates := map[string]interface{}{
		"title":      title,
		"content":    content,
		"order":      order,
		"updated_at": time.Now(),
	}

	if err := s.repo.UpdatePartial(ctx, partID, updates); err != nil {
		return err
	}

	// Update test cases
	return s.repo.UpdateTestCases(ctx, partID, testCases)
}
