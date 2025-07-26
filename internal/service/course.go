package service

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/repository"
	"context"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

type CourseService struct {
	courseRepo     repository.CourseRepository
	partRepo       repository.PartRepository
	completionRepo repository.CompletionRepository
	storagePath    string
}

func NewCourseService(
	courseRepo repository.CourseRepository,
	partRepo repository.PartRepository,
	completionRepo repository.CompletionRepository,
	storagePath string,
) *CourseService {
	return &CourseService{
		courseRepo:     courseRepo,
		partRepo:       partRepo,
		completionRepo: completionRepo,
		storagePath:    storagePath,
	}
}

type CreateCourseRequest struct {
	CreatorID uuid.UUID     `json:"creator_id"`
	Title     string        `json:"title"`
	Thumbnail string        `json:"thumbnail"`
	Summary   string        `json:"summary"`
	Public    bool          `json:"public"`
	Parts     []PartRequest `json:"parts"`
	Tags      []string      `json:"tags"`
}

type PartRequest struct {
	Title     string            `json:"title"`
	Content   string            `json:"content"`
	Type      domain.PartType   `json:"type"`
	Order     int               `json:"order"`
	TestCases []TestCaseRequest `json:"test_cases"`
}

type TestCaseRequest struct {
	Input          string `json:"input"`
	ExpectedOutput string `json:"expected_output"`
	Visible        bool   `json:"visible"`
}

func (s *CourseService) CreateCourse(ctx context.Context, req CreateCourseRequest) (*domain.Course, error) {
	now := time.Now()
	// Upsert tags first
	tags, err := s.courseRepo.UpsertTags(ctx, req.Tags)
	if err != nil {
		return nil, err
	}

	course := &domain.Course{
		CreatorID: req.CreatorID,
		Title:     req.Title,
		Thumbnail: req.Thumbnail,
		Summary:   req.Summary,
		Public:    req.Public,
		CreatedAt: now,
		UpdatedAt: now,
		Tags:      tags,
	}

	// Convert request parts to domain parts
	for _, partReq := range req.Parts {
		part := domain.Part{
			Title:     partReq.Title,
			Content:   partReq.Content,
			Order:     partReq.Order,
			Type:      partReq.Type,
			CreatedAt: now,
			UpdatedAt: now,
		}

		// Only add test cases for coding parts
		if partReq.Type == domain.PartTypeCoding {
			for _, tcReq := range partReq.TestCases {
				part.TestCases = append(part.TestCases, domain.TestCase{
					Input:          tcReq.Input,
					ExpectedOutput: tcReq.ExpectedOutput,
					Visible:        tcReq.Visible,
				})
			}
		}

		course.Parts = append(course.Parts, part)
	}

	if err := s.courseRepo.Create(ctx, course); err != nil {
		return nil, err
	}

	return course, nil
}

func (s *CourseService) GetCourse(ctx context.Context, id uuid.UUID) (*domain.Course, error) {
	return s.courseRepo.GetByID(ctx, id)
}

func (s *CourseService) UpdateCourse(ctx context.Context, courseID uuid.UUID, req domain.UpdateCourseRequest) error {
	// Convert PartDTO to domain.Part for test case handling
	parts := make([]domain.PartDTO, len(req.Parts))
	for i, p := range req.Parts {
		testCases := make([]domain.TestCaseDTO, len(p.TestCases))
		for j, tc := range p.TestCases {
			testCases[j] = domain.TestCaseDTO{
				ID:             tc.ID,
				Input:          tc.Input,
				ExpectedOutput: tc.ExpectedOutput,
				Visible:        tc.Visible,
			}
		}

		parts[i] = domain.PartDTO{
			ID:        p.ID,
			Title:     p.Title,
			Content:   p.Content,
			Order:     p.Order,
			Type:      p.Type,
			TestCases: testCases,
		}
	}

	// Upsert tags first
	tags, err := s.courseRepo.UpsertTags(ctx, req.Tags)
	if err != nil {
		return err
	}

	// Update course metadata
	updates := map[string]interface{}{
		"title":      req.Title,
		"summary":    req.Summary,
		"thumbnail":  req.Thumbnail,
		"public":     req.Public,
		"updated_at": time.Now(),
	}

	if err := s.courseRepo.UpdatePartial(ctx, courseID, updates); err != nil {
		return err
	}

	// Update tags
	course, err := s.courseRepo.GetByID(ctx, courseID)
	if err != nil {
		return err
	}

	// Replace tags
	if err := s.courseRepo.ReplaceTags(ctx, course, tags); err != nil {
		return err
	}

	// Handle parts updates
	return s.partRepo.UpdateCourseParts(ctx, courseID, parts)
}

func (s *CourseService) DeleteCourse(ctx context.Context, id uuid.UUID) error {
	return s.courseRepo.Delete(ctx, id)
}

func (s *CourseService) ListPublicCourses(ctx context.Context) ([]domain.Course, error) {
	return s.courseRepo.GetAllPublic(ctx)
}

func (s *CourseService) ListUserCourses(ctx context.Context, userID uuid.UUID) ([]domain.Course, error) {
	return s.courseRepo.GetByCreator(ctx, userID)
}

func (s *CourseService) IsCourseCreator(ctx context.Context, courseID, userID uuid.UUID) (bool, error) {
	course, err := s.courseRepo.GetByID(ctx, courseID)
	if err != nil {
		return false, err
	}

	return course.CreatorID == userID, nil
}

func (s *CourseService) ListPublicCoursesPaginated(ctx context.Context, page, perPage int) (*domain.CoursePagination, error) {
	offset := (page - 1) * perPage

	courses, err := s.courseRepo.GetPublicPaginated(ctx, offset, perPage)
	if err != nil {
		return nil, err
	}

	total, err := s.courseRepo.CountPublic(ctx)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(perPage)))

	return &domain.CoursePagination{
		Courses:    courses,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}, nil
}

func (s *CourseService) ListUserCoursesPaginated(ctx context.Context, userID uuid.UUID, page, perPage int) (*domain.CoursePagination, error) {
	offset := (page - 1) * perPage

	courses, err := s.courseRepo.GetByCreatorPaginated(ctx, userID, offset, perPage)
	if err != nil {
		return nil, err
	}

	total, err := s.courseRepo.CountByCreator(ctx, userID)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(perPage)))

	return &domain.CoursePagination{
		Courses:    courses,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}, nil
}

func (s *CourseService) GetCourseWithProgress(ctx context.Context, courseID uuid.UUID, userID uuid.UUID) (*domain.Course, error) {
	course, err := s.courseRepo.GetByID(ctx, courseID)
	if err != nil {
		return nil, err
	}

	// Get completion count
	completedCount, err := s.completionRepo.CountForUserInCourse(ctx, userID, courseID)
	if err != nil {
		return course, nil // Return course without progress if error
	}

	// Calculate progress
	totalParts := int64(len(course.Parts))
	progress := 0.0
	if totalParts > 0 {
		progress = math.Round(float64(completedCount) / float64(totalParts) * 100)
	}

	course.CompletedParts = int(completedCount)
	course.TotalParts = int(totalParts)
	course.Progress = progress

	return course, nil
}

func (s *CourseService) AddFile(ctx context.Context, courseID uuid.UUID, req domain.AddFileRequest, fileData []byte) (*domain.CourseFile, error) {
	// Create storage directory if needed
	storagePath := filepath.Join(s.storagePath, "courses", courseID.String())
	if err := os.MkdirAll(storagePath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create storage directory: %w", err)
	}
	log.Printf("STORAGE PATH: %v", storagePath)

	// Create unique filename
	fileID := uuid.New()

	ext := filepath.Ext(req.Name)
	if ext == "" {
		ext = ".bin"
	}
	filename := fileID.String() + ext
	filePath := filepath.Join(storagePath, filename)

	log.Printf("FILE: %v", storagePath)

	// Save file
	if err := os.WriteFile(filePath, fileData, 0644); err != nil {
		return nil, err
	}

	// Create file record
	file := &domain.CourseFile{
		ID:         fileID,
		Name:       req.Name,
		Path:       filePath,
		Size:       int64(len(fileData)),
		Visibility: req.Visibility,
		CreatedAt:  time.Now(),
	}

	if err := s.courseRepo.AddFile(ctx, courseID, file); err != nil {
		os.Remove(filePath) // Clean up if DB fails
		return nil, err
	}

	return file, nil
}

func (s *CourseService) UpdateFile(ctx context.Context, fileID uuid.UUID, req domain.UpdateFileRequest) error {
	updates := map[string]interface{}{
		"name":       req.Name,
		"visibility": req.Visibility,
	}
	return s.courseRepo.UpdateFile(ctx, fileID, updates)
}

func (s *CourseService) DeleteFile(ctx context.Context, fileID uuid.UUID) error {
	file, err := s.courseRepo.GetFileByID(ctx, fileID)
	if err != nil {
		return err
	}

	if err := s.courseRepo.DeleteFile(ctx, fileID); err != nil {
		return err
	}

	// Delete physical file
	return os.Remove(file.Path)
}

func (s *CourseService) GetCourseFiles(ctx context.Context, courseID uuid.UUID) ([]domain.CourseFile, error) {
	return s.courseRepo.GetCourseFiles(ctx, courseID)
}

func (s *CourseService) DownloadFile(ctx context.Context, fileID uuid.UUID) ([]byte, *domain.CourseFile, error) {
	file, err := s.courseRepo.GetFileByID(ctx, fileID)
	if err != nil {
		return nil, nil, err
	}

	data, err := os.ReadFile(file.Path)
	if err != nil {
		return nil, nil, err
	}

	return data, file, nil
}
