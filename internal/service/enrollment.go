package service

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/repository"
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

type EnrollmentService struct {
	enrollmentRepo    repository.EnrollmentRepository
	courseRepo        repository.CourseRepository
	completionService *CompletionService
}

func NewEnrollmentService(
	enrollmentRepo repository.EnrollmentRepository,
	courseRepo repository.CourseRepository,
	completionService *CompletionService,
) *EnrollmentService {
	return &EnrollmentService{
		enrollmentRepo:    enrollmentRepo,
		courseRepo:        courseRepo,
		completionService: completionService,
	}
}

func (s *EnrollmentService) Enroll(ctx context.Context, userID, courseID uuid.UUID) error {
	// Check if course exists
	course, err := s.courseRepo.GetByID(ctx, courseID)
	if err != nil {
		return errors.New("course not found")
	}

	// Prevent enrolling in private courses
	if !course.Public {
		return errors.New("cannot enroll in private course")
	}

	// Check if already enrolled
	isEnrolled, err := s.enrollmentRepo.IsEnrolled(ctx, userID, courseID)
	if err != nil {
		return err
	}
	if isEnrolled {
		return errors.New("already enrolled")
	}

	return s.enrollmentRepo.Enroll(ctx, userID, courseID)
}

func (s *EnrollmentService) Unenroll(ctx context.Context, userID, courseID uuid.UUID) error {
	return s.enrollmentRepo.Unenroll(ctx, userID, courseID)
}

func (s *EnrollmentService) IsEnrolled(ctx context.Context, userID, courseID uuid.UUID) (bool, error) {
	return s.enrollmentRepo.IsEnrolled(ctx, userID, courseID)
}

func (s *EnrollmentService) GetEnrolledCourses(ctx context.Context, userID uuid.UUID) ([]domain.Course, error) {
	return s.enrollmentRepo.GetEnrolledCourses(ctx, userID)
}

func (s *EnrollmentService) CountEnrollments(ctx context.Context, courseID uuid.UUID) (int64, error) {
	return s.enrollmentRepo.CountEnrollments(ctx, courseID)
}

func (s *EnrollmentService) GetEnrolledUsers(ctx context.Context, courseID uuid.UUID) ([]domain.User, error) {
	return s.enrollmentRepo.GetEnrolledUsers(ctx, courseID)
}

func (s *EnrollmentService) GetEnrollmentStatus(ctx context.Context, userID, courseID uuid.UUID) (domain.EnrollmentStatus, error) {
	return s.enrollmentRepo.GetEnrollmentStatus(ctx, userID, courseID)
}

func (s *EnrollmentService) UpdateEnrollmentStatus(ctx context.Context, userID, courseID uuid.UUID, status domain.EnrollmentStatus) error {
	return s.enrollmentRepo.UpdateEnrollmentStatus(ctx, userID, courseID, status)
}

func (s *EnrollmentService) GetRecentEnrollments(ctx context.Context, courseID uuid.UUID, limit int) ([]domain.Enrollment, error) {
	return s.enrollmentRepo.GetRecentEnrollments(ctx, courseID, limit)
}

func (s *EnrollmentService) GetEnrollmentStats(ctx context.Context, courseID uuid.UUID) (*domain.EnrollmentStats, error) {
	stats, err := s.enrollmentRepo.GetEnrollmentStats(ctx, courseID)
	if err != nil {
		return nil, err
	}

	// Get all enrolled users
	enrolledUsers, err := s.enrollmentRepo.GetEnrolledUsers(ctx, courseID)
	if err != nil {
		return nil, err
	}

	// Get course to determine total parts
	course, err := s.courseRepo.GetByID(ctx, courseID)
	if err != nil {
		return nil, err
	}
	totalParts := len(course.Parts)

	// Calculate completion rate
	if len(enrolledUsers) > 0 && totalParts > 0 {
		var completedCount int
		for _, user := range enrolledUsers {
			// Get user's completion count for this course
			userCompletions, err := s.completionService.CountCompletionsForUser(ctx, user.ID, courseID)
			if err != nil {
				return nil, err
			}

			if userCompletions == int64(totalParts) {
				completedCount++
			}
		}
		stats.CompletionRate = float64(completedCount) / float64(len(enrolledUsers)) * 100
	} else {
		stats.CompletionRate = 0
	}

	return stats, nil
}

func (s *EnrollmentService) GetUserCourseProgress(ctx context.Context, userID, courseID uuid.UUID) (*domain.UserCourseProgress, error) {
	// Check if enrolled
	isEnrolled, err := s.enrollmentRepo.IsEnrolled(ctx, userID, courseID)
	if err != nil || !isEnrolled {
		return nil, errors.New("user is not enrolled in this course")
	}

	// Get course parts count
	course, err := s.courseRepo.GetByID(ctx, courseID)
	if err != nil {
		return nil, err
	}
	totalParts := len(course.Parts)

	progress := &domain.UserCourseProgress{
		CourseID:   courseID,
		TotalParts: totalParts,
		// CompletedParts: completedParts,
		LastAccessed: time.Now(), // Would need to track this
	}

	return progress, nil
}
