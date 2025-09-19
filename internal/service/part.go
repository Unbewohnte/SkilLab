package service

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/pkg/sandbox"
	"Unbewohnte/SkilLab/internal/repository"
	"context"
	"errors"
	"log"
	"strings"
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
	mediaRepo      repository.PartMediaRepository
}

func NewPartService(
	repo repository.PartRepository,
	userRepo repository.UserRepository,
	courseRepo repository.CourseRepository,
	grader GraderService,
	completionRepo repository.CompletionRepository,
	mediaRepo repository.PartMediaRepository,
) *PartService {
	return &PartService{
		repo:           repo,
		userRepo:       userRepo,
		courseRepo:     courseRepo,
		grader:         grader,
		completionRepo: completionRepo,
		mediaRepo:      mediaRepo,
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
		// Check if completion already exists
		completion, err := s.completionRepo.GetByUserAndPart(ctx, userID, partID)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("Error checking completion: %v", err)
		}

		// If no completion exists, create one
		if completion == nil {
			_, err := s.completionRepo.Create(ctx, domain.Completion{
				UserID:      userID,
				PartID:      partID,
				CompletedAt: time.Now(),
			})
			if err != nil {
				log.Printf("Failed to create completion: %v", err)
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

	media, err := s.mediaRepo.GetByPartID(ctx, partID)
	if err != nil {
		return part, nil
	}

	part.Media = media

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

func (s *PartService) AddMedia(ctx context.Context, partID uuid.UUID, fileName string, data []byte, mimeType string) (*domain.PartMedia, error) {
	// Determine media type from mimeType
	var mediaType domain.MediaType
	switch {
	case strings.HasPrefix(mimeType, "image/"):
		mediaType = domain.MediaTypeImage
	case strings.HasPrefix(mimeType, "video/"):
		mediaType = domain.MediaTypeVideo
	case strings.HasPrefix(mimeType, "audio/"):
		mediaType = domain.MediaTypeAudio
	default:
		return nil, errors.New("unsupported media type")
	}

	media := &domain.PartMedia{
		ID:        uuid.New(),
		PartID:    partID,
		FileName:  fileName,
		Data:      data,
		MimeType:  mimeType,
		MediaType: mediaType,
		CreatedAt: time.Now(),
	}

	if err := s.mediaRepo.Create(ctx, media); err != nil {
		return nil, err
	}

	return media, nil
}

func (s *PartService) GetMedia(ctx context.Context, mediaID uuid.UUID) (*domain.PartMedia, error) {
	return s.mediaRepo.GetByID(ctx, mediaID)
}

func (s *PartService) GetPartMedia(ctx context.Context, partID uuid.UUID) ([]domain.PartMedia, error) {
	return s.mediaRepo.GetByPartID(ctx, partID)
}

func (s *PartService) DeleteMedia(ctx context.Context, mediaID uuid.UUID) error {
	return s.mediaRepo.Delete(ctx, mediaID)
}
