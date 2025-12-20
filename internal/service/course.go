package service

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/repository"
	"context"
	"errors"
	"log"
	"math"
	"net/http"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CourseService struct {
	courseRepo     repository.CourseRepository
	partRepo       repository.PartRepository
	completionRepo repository.CompletionRepository
}

func NewCourseService(
	courseRepo repository.CourseRepository,
	partRepo repository.PartRepository,
	completionRepo repository.CompletionRepository,
) *CourseService {
	return &CourseService{
		courseRepo:     courseRepo,
		partRepo:       partRepo,
		completionRepo: completionRepo,
	}
}

type ThumbnailData struct {
	FileName string `json:"file_name"`
	Data     []byte `json:"data"`
	MimeType string `json:"mime_type"`
}

type CreateCourseRequest struct {
	CreatorID uuid.UUID     `json:"creator_id"`
	Title     string        `json:"title"`
	Thumbnail ThumbnailData `json:"thumbnail"`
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

	// Add thumbnail if provided
	if len(req.Thumbnail.Data) > 0 {
		thumbnail := &domain.Thumbnail{
			ID:        uuid.New(),
			Data:      req.Thumbnail.Data,
			MimeType:  req.Thumbnail.MimeType,
			Size:      int64(len(req.Thumbnail.Data)),
			CreatedAt: now,
		}

		if err := s.courseRepo.AddThumbnail(ctx, course.ID, thumbnail); err != nil {
			// If thumbnail creation fails, we still return the course but log the error
			log.Printf("Failed to add thumbnail to course %s: %v", course.ID, err)
		} else {
			// Associate thumbnail with course
			course.Thumbnail = *thumbnail
		}
	}

	return course, nil
}

func (s *CourseService) GetCourse(ctx context.Context, id uuid.UUID) (*domain.Course, error) {
	return s.courseRepo.GetByID(ctx, id)
}

func (s *CourseService) UpdateCourse(ctx context.Context, courseID uuid.UUID, req domain.UpdateCourseRequest) error {
	parts := make([]domain.PartDTO, len(req.Parts))
	for i, p := range req.Parts {
		parts[i] = domain.PartDTO{
			ID:    p.ID,
			Title: p.Title,
			Order: p.Order,
			Type:  p.Type,
		}
	}

	// Upsert tags first
	tags, err := s.courseRepo.UpsertTags(ctx, req.Tags)
	if err != nil {
		return err
	}

	updates := map[string]interface{}{
		"title":      req.Title,
		"summary":    req.Summary,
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
	// Determine MIME type
	mimeType := http.DetectContentType(fileData)

	// Create file record
	file := &domain.CourseFile{
		ID:         uuid.New(),
		Name:       req.Name,
		Data:       fileData,
		Size:       int64(len(fileData)),
		MimeType:   mimeType,
		Visibility: req.Visibility,
		CreatedAt:  time.Now(),
	}

	if err := s.courseRepo.AddFile(ctx, courseID, file); err != nil {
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
	return s.courseRepo.DeleteFile(ctx, fileID)
}

func (s *CourseService) GetCourseFiles(ctx context.Context, courseID uuid.UUID) ([]domain.CourseFile, error) {
	return s.courseRepo.GetCourseFiles(ctx, courseID)
}

func (s *CourseService) DownloadFile(ctx context.Context, fileID uuid.UUID) ([]byte, *domain.CourseFile, error) {
	file, err := s.courseRepo.GetFileByID(ctx, fileID)
	if err != nil {
		return nil, nil, err
	}

	return file.Data, file, nil
}

func (s *CourseService) GetThumbnail(ctx context.Context, courseID uuid.UUID) (*domain.Thumbnail, error) {
	return s.courseRepo.GetThumbnail(ctx, courseID)
}

func (s *CourseService) UpdateThumbnail(ctx context.Context, courseID uuid.UUID, thumbnail *domain.Thumbnail) error {
	// Check if thumbnail already exists
	existing, err := s.courseRepo.GetThumbnail(ctx, courseID)
	if err != nil {
		return err
	}

	if existing == nil {
		// Create new thumbnail
		return s.courseRepo.AddThumbnail(ctx, courseID, thumbnail)
	}

	// Update existing thumbnail
	return s.courseRepo.UpdateThumbnail(ctx, courseID, thumbnail)
}

func (s *CourseService) UpdateCourseThumbnail(ctx context.Context, courseID uuid.UUID, thumbnailData ThumbnailData) error {
	// Create or update thumbnail
	thumbnail := &domain.Thumbnail{
		ID:        uuid.New(),
		Data:      thumbnailData.Data,
		MimeType:  thumbnailData.MimeType,
		Size:      int64(len(thumbnailData.Data)),
		CreatedAt: time.Now(),
	}

	// Check if thumbnail already exists
	existingThumbnail, err := s.courseRepo.GetThumbnail(ctx, courseID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	if existingThumbnail != nil {
		// Update existing thumbnail
		return s.courseRepo.UpdateThumbnail(ctx, courseID, thumbnail)
	} else {
		// Create new thumbnail
		return s.courseRepo.AddThumbnail(ctx, courseID, thumbnail)
	}
}

func (s *CourseService) GetAll(ctx context.Context) ([]domain.Course, error) {
	return s.courseRepo.GetAll(ctx)
}

func (s *CourseService) UpdateCourseBasicInfo(ctx context.Context, courseID uuid.UUID, req domain.UpdateCourseBasicInfoRequest) error {
	// Get existing course to ensure it exists
	_, err := s.courseRepo.GetByID(ctx, courseID)
	if err != nil {
		return err
	}

	// Prepare updates for basic info
	updates := map[string]interface{}{
		"title":      req.Title,
		"summary":    req.Summary,
		"public":     req.Public,
		"updated_at": time.Now(),
	}

	// Update course basic info
	if err := s.courseRepo.UpdatePartial(ctx, courseID, updates); err != nil {
		return err
	}

	// Handle tags if provided
	if req.Tags != nil {
		// Upsert tags first
		tags, err := s.courseRepo.UpsertTags(ctx, req.Tags)
		if err != nil {
			return err
		}

		// Get course again (after update)
		course, err := s.courseRepo.GetByID(ctx, courseID)
		if err != nil {
			return err
		}

		// Replace tags
		if err := s.courseRepo.ReplaceTags(ctx, course, tags); err != nil {
			return err
		}
	}

	return nil
}
