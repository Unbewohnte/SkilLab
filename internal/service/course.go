package service

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/repository"
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

type CourseService struct {
	courseRepo repository.CourseRepository
	userRepo   repository.UserRepository
	roleRepo   repository.RoleRepository
}

func (s *CourseService) GetCourse(ctx context.Context, id uuid.UUID) (*domain.Course, error) {
	if id == uuid.Nil {
		return nil, errors.New("invalid course ID")
	}

	course, err := s.courseRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return course, nil
}

func (s *CourseService) UpdateCourse(ctx context.Context, id uuid.UUID, update domain.Course) (*domain.Course, error) {
	// Validate input
	if id == uuid.Nil {
		return nil, errors.New("invalid course ID")
	}
	if update.Title == "" {
		return nil, errors.New("course title cannot be empty")
	}

	// Get existing course
	existing, err := s.courseRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Apply updates
	existing.Title = update.Title
	existing.Description = update.Description
	existing.UpdatedAt = time.Now()

	// Save updates
	updatedCourse, err := s.courseRepo.Update(ctx, *existing)
	if err != nil {
		return nil, err
	}

	return updatedCourse, nil
}

func (s *CourseService) AssignCreatorRole(ctx context.Context, userID uuid.UUID) error {
	// Get course creator role
	role, err := s.roleRepo.GetByName(ctx, "course_creator")
	if err != nil {
		return err
	}

	// Add role to user
	return s.userRepo.AddRole(ctx, userID, role.ID)
}

func (s *CourseService) CreateCourse(ctx context.Context, course domain.Course) (*domain.Course, error) {
	// Auto-set timestamps if not provided
	if course.CreatedAt.IsZero() {
		course.CreatedAt = time.Now()
	}
	if course.UpdatedAt.IsZero() {
		course.UpdatedAt = time.Now()
	}

	return s.courseRepo.Create(ctx, course)
}
