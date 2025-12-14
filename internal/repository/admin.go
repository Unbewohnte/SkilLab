package repository

import (
	"Unbewohnte/SkilLab/internal/domain"
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AdminRepository interface {
	GetStats(ctx context.Context) (*domain.AdminStats, error)
	GetRecentActivities(ctx context.Context, limit int) ([]domain.AdminAction, error)
	LogAction(ctx context.Context, action *domain.AdminAction) error
	GetUserGrowth(ctx context.Context, days int) ([]domain.GrowthData, error)
	CountCourses(ctx context.Context) (int64, error)
	CountEnrollments(ctx context.Context) (int64, error)
	CountSubmissions(ctx context.Context) (int64, error)
}

type adminRepository struct {
	db *gorm.DB
}

func NewAdminRepository(db *gorm.DB) AdminRepository {
	return &adminRepository{db: db}
}

func (r *adminRepository) GetStats(ctx context.Context) (*domain.AdminStats, error) {
	stats := &domain.AdminStats{}

	// Total users
	var totalUsers int64
	if err := r.db.WithContext(ctx).Model(&domain.User{}).Count(&totalUsers).Error; err != nil {
		return nil, err
	}
	stats.TotalUsers = int(totalUsers)

	// Total courses
	var totalCourses int64
	if err := r.db.WithContext(ctx).Model(&domain.Course{}).Count(&totalCourses).Error; err != nil {
		return nil, err
	}
	stats.TotalCourses = int(totalCourses)

	// Total enrollments
	var totalEnrollments int64
	if err := r.db.WithContext(ctx).Model(&domain.Enrollment{}).Count(&totalEnrollments).Error; err != nil {
		return nil, err
	}
	stats.TotalEnrollments = int(totalEnrollments)

	// Total submissions
	var totalSubmissions int64
	if err := r.db.WithContext(ctx).Model(&domain.Submission{}).Count(&totalSubmissions).Error; err != nil {
		return nil, err
	}
	stats.TotalSubmissions = int(totalSubmissions)

	// Get popular courses (top 5 by enrollment count)
	popularCourses, err := r.getPopularCourses(ctx, 5)
	if err != nil {
		return nil, err
	}
	stats.PopularCourses = popularCourses

	return stats, nil
}

func (r *adminRepository) getPopularCourses(ctx context.Context, limit int) ([]domain.PopularCourse, error) {
	var results []struct {
		CourseID    uuid.UUID
		Title       string
		CreatorID   uuid.UUID
		Enrollments int64
		Completions int64
	}

	// Get courses with their enrollment and completion counts
	err := r.db.WithContext(ctx).
		Table("courses").
		Select("courses.id as course_id, courses.title, courses.creator_id, " +
			"COALESCE(enrollment_counts.enrollment_count, 0) as enrollments, " +
			"COALESCE(completion_counts.completion_count, 0) as completions").
		Joins("LEFT JOIN (SELECT course_id, COUNT(*) as enrollment_count FROM enrollments WHERE status = 'active' GROUP BY course_id) as enrollment_counts ON courses.id = enrollment_counts.course_id").
		Joins("LEFT JOIN (SELECT p.course_id, COUNT(*) as completion_count FROM completions c JOIN parts p ON c.part_id = p.id GROUP BY p.course_id) as completion_counts ON courses.id = completion_counts.course_id").
		Order("enrollments DESC").
		Limit(limit).
		Scan(&results).Error

	if err != nil {
		return nil, err
	}

	// Get creator names for each course
	popularCourses := make([]domain.PopularCourse, len(results))
	for i, result := range results {
		// Get creator name
		var creatorName string
		err := r.db.WithContext(ctx).
			Table("users").
			Select("email").
			Where("id = ?", result.CreatorID).
			Scan(&creatorName).Error

		if err != nil {
			creatorName = "Unknown"
		}

		// Calculate completion rate
		var completionRate float64
		if result.Enrollments > 0 {
			completionRate = float64(result.Completions) / float64(result.Enrollments) * 100
		}

		popularCourses[i] = domain.PopularCourse{
			ID:             result.CourseID,
			Title:          result.Title,
			CreatorName:    creatorName,
			Enrollments:    result.Enrollments,
			CompletionRate: completionRate,
		}
	}

	return popularCourses, nil
}

func (r *adminRepository) GetRecentActivities(ctx context.Context, limit int) ([]domain.AdminAction, error) {
	var activities []domain.AdminAction
	err := r.db.WithContext(ctx).
		Preload("User").
		Order("created_at DESC").
		Limit(limit).
		Find(&activities).Error
	return activities, err
}

func (r *adminRepository) LogAction(ctx context.Context, action *domain.AdminAction) error {
	if action.Details == nil {
		action.Details = domain.JSONB{}
	}
	return r.db.WithContext(ctx).Create(action).Error
}

func (r *adminRepository) GetUserGrowth(ctx context.Context, days int) ([]domain.GrowthData, error) {
	var growth []domain.GrowthData
	endDate := time.Now().Truncate(24 * time.Hour)
	startDate := endDate.AddDate(0, 0, -days)

	currentDate := startDate
	for !currentDate.After(endDate) {
		nextDay := currentDate.AddDate(0, 0, 1)

		var count int64
		err := r.db.WithContext(ctx).Model(&domain.User{}).
			Where("created_at >= ? AND created_at < ?", currentDate, nextDay).
			Count(&count).Error

		if err != nil {
			return nil, err
		}

		growth = append(growth, domain.GrowthData{
			Date:  currentDate,
			Count: int(count),
		})

		currentDate = nextDay
	}

	return growth, nil
}

func (r *adminRepository) CountCourses(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&domain.Course{}).Count(&count).Error
	return count, err
}

func (r *adminRepository) CountEnrollments(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&domain.Enrollment{}).Count(&count).Error
	return count, err
}

func (r *adminRepository) CountSubmissions(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&domain.Submission{}).Count(&count).Error
	return count, err
}
