package service

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/repository"
	"context"
	"time"

	"github.com/google/uuid"
)

// type CourseService struct {
// 	courseRepo repository.CourseRepository
// 	userRepo   repository.UserRepository
// 	roleRepo   repository.RoleRepository
// }

// func (s *CourseService) GetCourse(ctx context.Context, id uuid.UUID) (*domain.Course, error) {
// 	if id == uuid.Nil {
// 		return nil, errors.New("invalid course ID")
// 	}

// 	course, err := s.courseRepo.GetByID(ctx, id)
// 	if err != nil {
// 		return nil, err
// 	}

// 	return course, nil
// }

// func (s *CourseService) UpdateCourse(ctx context.Context, id uuid.UUID, update domain.Course) (*domain.Course, error) {
// 	// Validate input
// 	if id == uuid.Nil {
// 		return nil, errors.New("invalid course ID")
// 	}
// 	if update.Title == "" {
// 		return nil, errors.New("course title cannot be empty")
// 	}

// 	// Get existing course
// 	existing, err := s.courseRepo.GetByID(ctx, id)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// Apply updates
// 	existing.Title = update.Title
// 	existing.Description = update.Description
// 	existing.UpdatedAt = time.Now()

// 	// Save updates
// 	updatedCourse, err := s.courseRepo.Update(ctx, *existing)
// 	if err != nil {
// 		return nil, err
// 	}

// 	return updatedCourse, nil
// }

// func (s *CourseService) AssignCreatorRole(ctx context.Context, userID uuid.UUID) error {
// 	// Get course creator role
// 	role, err := s.roleRepo.GetByName(ctx, "course_creator")
// 	if err != nil {
// 		return err
// 	}

// 	// Add role to user
// 	return s.userRepo.AddRole(ctx, userID, role.ID)
// }

// func (s *CourseService) CreateCourse(ctx context.Context, course domain.Course) (*domain.Course, error) {
// 	// Auto-set timestamps if not provided
// 	if course.CreatedAt.IsZero() {
// 		course.CreatedAt = time.Now()
// 	}
// 	if course.UpdatedAt.IsZero() {
// 		course.UpdatedAt = time.Now()
// 	}

// 	return s.courseRepo.Create(ctx, course)
// }

type CourseService struct {
	courseRepo repository.CourseRepository
}

func NewCourseService(courseRepo repository.CourseRepository) *CourseService {
	return &CourseService{courseRepo: courseRepo}
}

type CreateCourseRequest struct {
	CreatorID uuid.UUID     `json:"creator_id"`
	Name      string        `json:"name"`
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
		Name:      req.Name,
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

func (s *CourseService) UpdateCourse(ctx context.Context, course *domain.Course) error {
	course.UpdatedAt = time.Now()
	return s.courseRepo.Update(ctx, course)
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

// Additional helper methods
func (s *CourseService) IsCourseCreator(ctx context.Context, courseID, userID uuid.UUID) (bool, error) {
	course, err := s.courseRepo.GetByID(ctx, courseID)
	if err != nil {
		return false, err
	}
	return course.CreatorID == userID, nil
}
