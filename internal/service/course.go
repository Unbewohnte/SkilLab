package service

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/repository"
	"context"
	"time"

	"github.com/google/uuid"
)

type CourseService struct {
	courseRepo repository.CourseRepository
	partRepo   repository.PartRepository
}

func NewCourseService(courseRepo repository.CourseRepository, partRepo repository.PartRepository) *CourseService {
	return &CourseService{
		courseRepo: courseRepo,
		partRepo:   partRepo,
	}
}

type CreateCourseRequest struct {
	CreatorID uuid.UUID     `json:"creator_id"`
	Title     string        `json:"title"`
	Thumbnail string        `json:"thumbnail"`
	Summary   string        `json:"summary"`
	Public    bool          `json:"public"`
	Parts     []PartRequest `json:"parts"`
}

type PartRequest struct {
	Title     string            `json:"title"`
	Content   string            `json:"content"`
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
	course := &domain.Course{
		CreatorID: req.CreatorID,
		Title:     req.Title,
		Thumbnail: req.Thumbnail,
		Summary:   req.Summary,
		Public:    req.Public,
		CreatedAt: now,
		UpdatedAt: now,
	}

	// Convert request parts to domain parts
	for _, partReq := range req.Parts {
		part := domain.Part{
			Title:     partReq.Title,
			Content:   partReq.Content,
			Order:     partReq.Order,
			CreatedAt: now,
			UpdatedAt: now,
		}

		// Convert test cases
		for _, tcReq := range partReq.TestCases {
			part.TestCases = append(part.TestCases, domain.TestCase{
				Input:          tcReq.Input,
				ExpectedOutput: tcReq.ExpectedOutput,
				Visible:        tcReq.Visible,
			})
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

	// Handle parts updates
	return s.partRepo.UpdateCourseParts(ctx, courseID, req.Parts)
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
