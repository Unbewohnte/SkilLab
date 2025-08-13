package repository

import (
	"Unbewohnte/SkilLab/internal/domain"
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type EnrollmentRepository interface {
	Enroll(ctx context.Context, userID, courseID uuid.UUID) error
	Unenroll(ctx context.Context, userID, courseID uuid.UUID) error
	IsEnrolled(ctx context.Context, userID, courseID uuid.UUID) (bool, error)
	GetEnrolledCourses(ctx context.Context, userID uuid.UUID) ([]domain.Course, error)
	CountEnrollments(ctx context.Context, courseID uuid.UUID) (int64, error)
	GetEnrolledUsers(ctx context.Context, courseID uuid.UUID) ([]domain.User, error)
	GetEnrollmentStatus(ctx context.Context, userID, courseID uuid.UUID) (domain.EnrollmentStatus, error)
	UpdateEnrollmentStatus(ctx context.Context, userID, courseID uuid.UUID, status domain.EnrollmentStatus) error
	GetRecentEnrollments(ctx context.Context, courseID uuid.UUID, limit int) ([]domain.Enrollment, error)
	GetEnrollmentStats(ctx context.Context, courseID uuid.UUID) (*domain.EnrollmentStats, error)
}

type enrollmentRepository struct {
	db *gorm.DB
}

func NewUserCourseRepository(db *gorm.DB) EnrollmentRepository {
	return &enrollmentRepository{db: db}
}

func (r *enrollmentRepository) Enroll(ctx context.Context, userID, courseID uuid.UUID) error {
	enrollment := domain.Enrollment{
		UserID:     userID,
		CourseID:   courseID,
		EnrolledAt: time.Now(),
		Status:     domain.EnrollmentActive,
	}
	return r.db.WithContext(ctx).Create(&enrollment).Error
}

func (r *enrollmentRepository) Unenroll(ctx context.Context, userID, courseID uuid.UUID) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND course_id = ?", userID, courseID).
		Delete(&domain.Enrollment{}).Error
}

func (r *enrollmentRepository) IsEnrolled(ctx context.Context, userID, courseID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&domain.Enrollment{}).
		Where("user_id = ? AND course_id = ? AND status = ?",
			userID, courseID, domain.EnrollmentActive).
		Count(&count).Error
	return count > 0, err
}

func (r *enrollmentRepository) GetEnrolledCourses(ctx context.Context, userID uuid.UUID) ([]domain.Course, error) {
	var courses []domain.Course
	err := r.db.WithContext(ctx).
		Joins("JOIN user_courses ON user_courses.course_id = courses.id").
		Where("user_courses.user_id = ? AND user_courses.status = ?",
			userID, domain.EnrollmentActive).
		Preload("Tags").
		Find(&courses).Error
	return courses, err
}

func (r *enrollmentRepository) CountEnrollments(ctx context.Context, courseID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&domain.Enrollment{}).
		Where("course_id = ? AND status = ?", courseID, domain.EnrollmentActive).
		Count(&count).Error
	return count, err
}

func (r *enrollmentRepository) GetEnrolledUsers(ctx context.Context, courseID uuid.UUID) ([]domain.User, error) {
	var users []domain.User
	err := r.db.WithContext(ctx).
		Joins("JOIN user_courses ON user_courses.user_id = users.id").
		Where("user_courses.course_id = ? AND user_courses.status = ?",
			courseID, domain.EnrollmentActive).
		Preload("Roles").
		Find(&users).Error
	return users, err
}

func (r *enrollmentRepository) GetEnrollmentStatus(ctx context.Context, userID, courseID uuid.UUID) (domain.EnrollmentStatus, error) {
	var userCourse domain.Enrollment
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND course_id = ?", userID, courseID).
		First(&userCourse).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	return userCourse.Status, err
}

func (r *enrollmentRepository) UpdateEnrollmentStatus(ctx context.Context, userID, courseID uuid.UUID, status domain.EnrollmentStatus) error {
	return r.db.WithContext(ctx).
		Model(&domain.Enrollment{}).
		Where("user_id = ? AND course_id = ?", userID, courseID).
		Update("status", status).Error
}

func (r *enrollmentRepository) GetRecentEnrollments(ctx context.Context, courseID uuid.UUID, limit int) ([]domain.Enrollment, error) {
	var enrollments []domain.Enrollment
	err := r.db.WithContext(ctx).
		Where("course_id = ?", courseID).
		Order("enrolled_at DESC").
		Limit(limit).
		Find(&enrollments).Error
	return enrollments, err
}

func (r *enrollmentRepository) GetEnrollmentStats(ctx context.Context, courseID uuid.UUID) (*domain.EnrollmentStats, error) {
	var stats domain.EnrollmentStats

	// Get total enrollments
	if err := r.db.WithContext(ctx).
		Model(&domain.Enrollment{}).
		Where("course_id = ?", courseID).
		Count(&stats.TotalEnrollments).Error; err != nil {
		return nil, err
	}

	// Get active enrollments
	if err := r.db.WithContext(ctx).
		Model(&domain.Enrollment{}).
		Where("course_id = ? AND status = ?", courseID, domain.EnrollmentActive).
		Count(&stats.ActiveEnrollments).Error; err != nil {
		return nil, err
	}

	// Get dropped enrollments
	stats.DroppedEnrollments = stats.TotalEnrollments - stats.ActiveEnrollments

	// Get enrollment growth (last 30 days)
	thirtyDaysAgo := time.Now().AddDate(0, 0, -30)
	if err := r.db.WithContext(ctx).
		Model(&domain.Enrollment{}).
		Where("course_id = ? AND enrolled_at > ?", courseID, thirtyDaysAgo).
		Count(&stats.RecentEnrollments).Error; err != nil {
		return nil, err
	}

	return &stats, nil
}
