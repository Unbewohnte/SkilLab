package service

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/repository"
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CompletionService struct {
	repo repository.CompletionRepository
}

func NewCompletionService(repo repository.CompletionRepository) *CompletionService {
	return &CompletionService{repo: repo}
}

func (s *CompletionService) CreateCompletion(ctx context.Context, completion domain.Completion) (*domain.Completion, error) {
	return s.repo.Create(ctx, completion)
}

func (s *CompletionService) GetCompletion(ctx context.Context, userID, partID uuid.UUID) (*domain.Completion, error) {
	completion, err := s.repo.GetByUserAndPart(ctx, userID, partID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // Return nil instead of error for not found
		}
		return nil, err
	}
	return completion, nil
}

func (s *CompletionService) RecordCompletion(ctx context.Context, userID, partID uuid.UUID) error {
	// Check if completion already exists
	_, err := s.repo.GetByUserAndPart(ctx, userID, partID)
	if err == nil {
		return nil // Already completed, nothing to do
	}

	// Only proceed if the error is "not found"
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err // Return actual error if it's not "not found"
	}

	// Create new completion
	completion := domain.Completion{
		UserID:      userID,
		PartID:      partID,
		CompletedAt: time.Now(),
	}
	_, err = s.repo.Create(ctx, completion)
	return err
}

func (s *CompletionService) GetCompletionsForUser(ctx context.Context, userID, courseID uuid.UUID) ([]domain.Completion, error) {
	return s.repo.GetForUserInCourse(ctx, userID, courseID)
}

func (s *CompletionService) CountCompletionsForUser(ctx context.Context, userID, courseID uuid.UUID) (int64, error) {
	return s.repo.CountForUserInCourse(ctx, userID, courseID)
}

func (s *CompletionService) RecordCompletionIfNeeded(
	ctx context.Context,
	userID, partID uuid.UUID,
	partType domain.PartType,
) error {
	// Only for content parts
	if partType != domain.PartTypeContent {
		return nil
	}

	// Check if already completed
	completion, err := s.repo.GetByUserAndPart(ctx, userID, partID)
	if err != nil {
		return err
	}
	if completion != nil {
		return nil // already completed
	}

	// Create new completion
	_, err = s.repo.Create(ctx, domain.Completion{
		UserID:      userID,
		PartID:      partID,
		CompletedAt: time.Now(),
	})
	return err
}
