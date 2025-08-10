package service

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/pkg/sandbox"
	"Unbewohnte/SkilLab/internal/repository"
	"context"
	"errors"
	"log"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PartService struct {
	repo           repository.PartRepository
	userRepo       repository.UserRepository
	courseRepo     repository.CourseRepository
	grader         GraderService
	completionRepo repository.CompletionRepository
}

func NewPartService(
	repo repository.PartRepository,
	userRepo repository.UserRepository,
	courseRepo repository.CourseRepository,
	grader GraderService,
	completionRepo repository.CompletionRepository,
) *PartService {
	return &PartService{
		repo:           repo,
		userRepo:       userRepo,
		courseRepo:     courseRepo,
		grader:         grader,
		completionRepo: completionRepo,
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

func (s *PartService) SubmitSolution(
	ctx context.Context,
	userID, partID uuid.UUID,
	code, lang string,
) (*domain.GradeResult, error) {
	part, err := s.repo.GetWithTestCasesAndFiles(ctx, partID)
	if err != nil {
		return nil, err
	}

	// Process part files only
	var files []sandbox.ExecutionFile
	for _, f := range part.Files {
		files = append(files, sandbox.ExecutionFile{
			Name:    f.FileName,
			Content: f.Content,
		})
	}

	// Grade the solution
	result, err := s.grader.GradeSolution(ctx, code, lang, part.TestCases, files)
	if err != nil {
		return nil, err
	}

	// Record completion if all tests passed
	if result.Passed {
		// Use completionRepo directly
		_, err := s.completionRepo.GetByUserAndPart(ctx, userID, partID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				_, createErr := s.completionRepo.Create(ctx, domain.Completion{
					UserID:      userID,
					PartID:      partID,
					CompletedAt: time.Now(),
				})
				if createErr != nil {
					log.Printf("Failed to create completion: %v", createErr)
				}
			} else {
				log.Printf("Error checking completion: %v", err)
			}
		}
	}

	return result, nil
}

func (s *PartService) UpdatePart(
	ctx context.Context,
	partID uuid.UUID,
	title string,
	content string,
	partType domain.PartType,
	order int,
	testCases []domain.TestCase,
) error {
	// Get current part type BEFORE updating
	currentPart, err := s.repo.GetByID(ctx, partID)
	if err != nil {
		return err
	}

	updates := map[string]interface{}{
		"title":      title,
		"content":    content,
		"type":       partType,
		"order":      order,
		"updated_at": time.Now(),
	}

	// Handle test cases based on type change
	if currentPart.Type == domain.PartTypeCoding && partType != domain.PartTypeCoding {
		// Switching from coding to non-coding: delete all test cases
		if err := s.repo.DeleteAllTestCases(ctx, partID); err != nil {
			return err
		}
	} else if partType == domain.PartTypeCoding {
		// Staying as coding or switching to coding: update test cases
		if err := s.repo.UpdateTestCases(ctx, partID, testCases); err != nil {
			return err
		}
	}

	// Update part metadata last
	return s.repo.UpdatePartial(ctx, partID, updates)
}

func (s *PartService) GetPartWithTestCasesAndStatus(
	ctx context.Context,
	partID uuid.UUID,
	userID uuid.UUID,
) (*domain.Part, error) {
	part, err := s.repo.GetWithTestCases(ctx, partID)
	if err != nil {
		return nil, err
	}

	// Check if user has completed this part
	completion, err := s.completionRepo.GetByUserAndPart(ctx, userID, partID)
	if err == nil && completion != nil {
		part.IsCompleted = true
	}

	return part, nil
}

func (s *PartService) GetPartsCompletionStatus(
	ctx context.Context,
	userID uuid.UUID,
	partIDs []uuid.UUID,
) (map[uuid.UUID]bool, error) {
	statusMap := make(map[uuid.UUID]bool)

	for _, partID := range partIDs {
		completion, err := s.completionRepo.GetByUserAndPart(ctx, userID, partID)
		statusMap[partID] = err == nil && completion != nil // true if completed, false if not
	}

	return statusMap, nil
}

func (s *PartService) GetWithTestCasesAndFiles(
	ctx context.Context,
	partID uuid.UUID,
) (*domain.Part, error) {
	return s.repo.GetWithTestCasesAndFiles(ctx, partID)
}

func (s *PartService) AddPartFiles(
	ctx context.Context,
	partID uuid.UUID,
	files []domain.PartFile,
) error {
	return s.repo.AddPartFiles(ctx, partID, files)
}

func (s *PartService) DeletePartFile(
	ctx context.Context,
	fileID uuid.UUID,
) error {
	return s.repo.DeletePartFile(ctx, fileID)
}

func (s *PartService) GetPartWithFiles(
	ctx context.Context,
	partID uuid.UUID,
) (*domain.Part, error) {
	return s.repo.GetWithFiles(ctx, partID)
}

func (s *PartService) GetFull(
	ctx context.Context,
	partID uuid.UUID,
	userID uuid.UUID,
) (*domain.Part, error) {
	part, err := s.repo.GetWithTestCasesAndFiles(ctx, partID)
	if err != nil {
		return nil, err
	}

	if userID != uuid.Nil {
		completion, err := s.completionRepo.GetByUserAndPart(ctx, userID, partID)
		if err == nil && completion != nil {
			part.IsCompleted = true
		}
	}

	return part, nil
}

func (s *PartService) DownloadPartFile(
	ctx context.Context,
	fileID uuid.UUID,
) ([]byte, *domain.PartFile, error) {
	file, err := s.repo.GetPartFile(ctx, fileID)
	if err != nil {
		return nil, nil, err
	}
	return file.Content, file, nil
}
