package repository

import (
	"Unbewohnte/SkilLab/internal/domain"
	"context"
	"time"

	"gorm.io/gorm"
)

type AdminRepository interface {
	GetStats(ctx context.Context) (*domain.AdminStats, error)
	GetRecentActivities(ctx context.Context, limit int) ([]domain.AdminAction, error)
	LogAction(ctx context.Context, action *domain.AdminAction) error
	GetUserGrowth(ctx context.Context, days int) ([]domain.GrowthData, error)
	GetEnrollmentGrowth(ctx context.Context, days int) ([]domain.GrowthData, error)
	GetPopularCourses(ctx context.Context, limit int) ([]domain.CourseStats, error)
}

type adminRepository struct {
	db *gorm.DB
}

func NewAdminRepository(db *gorm.DB) AdminRepository {
	return &adminRepository{db: db}
}

func (r *adminRepository) GetStats(ctx context.Context) (*domain.AdminStats, error) {
	var stats domain.AdminStats

	// Total users
	if err := r.db.WithContext(ctx).Model(&domain.User{}).Count(&stats.TotalUsers).Error; err != nil {
		return nil, err
	}

	// Total courses
	if err := r.db.WithContext(ctx).Model(&domain.Course{}).Count(&stats.TotalCourses).Error; err != nil {
		return nil, err
	}

	// Total enrollments
	if err := r.db.WithContext(ctx).Model(&domain.Enrollment{}).Count(&stats.TotalEnrollments).Error; err != nil {
		return nil, err
	}

	// Total submissions
	if err := r.db.WithContext(ctx).Model(&domain.Submission{}).Count(&stats.TotalSubmissions).Error; err != nil {
		return nil, err
	}

	// New users (last 7 days)
	weekAgo := time.Now().AddDate(0, 0, -7)
	if err := r.db.WithContext(ctx).Model(&domain.User{}).
		Where("created_at >= ?", weekAgo).
		Count(&stats.NewUsers).Error; err != nil {
		return nil, err
	}

	// New courses (last 7 days)
	if err := r.db.WithContext(ctx).Model(&domain.Course{}).
		Where("created_at >= ?", weekAgo).
		Count(&stats.NewCourses).Error; err != nil {
		return nil, err
	}

	// Active users (last 30 days)
	monthAgo := time.Now().AddDate(0, 0, -30)
	if err := r.db.WithContext(ctx).Model(&domain.User{}).
		Where("last_login >= ?", monthAgo).
		Count(&stats.ActiveUsers).Error; err != nil {
		return nil, err
	}

	// Get growth data
	stats.UserGrowth, _ = r.GetUserGrowth(ctx, 30)
	stats.EnrollmentGrowth, _ = r.GetEnrollmentGrowth(ctx, 30)
	stats.PopularCourses, _ = r.GetPopularCourses(ctx, 5)

	// System health (simplified)
	stats.SystemHealth = domain.SystemHealth{
		Database:  true, // Would check database connection
		Storage:   true, // Would check storage
		API:       true, // Would check API endpoints
		Uptime:    99.9, // Would calculate from start time
		MemoryUse: 45.2, // Would get from system metrics
	}

	return &stats, nil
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

func (r *adminRepository) GetUserGrowth(ctx context.Context, days int) ([]domain.GrowthData, error) {
	var growth []domain.GrowthData

	// This would typically use a more efficient query for date-based aggregation
	// For simplicity, we'll get daily counts for the last `days` days
	for i := days - 1; i >= 0; i-- {
		date := time.Now().AddDate(0, 0, -i)
		startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
		endOfDay := startOfDay.AddDate(0, 0, 1)

		var count int64
		err := r.db.WithContext(ctx).Model(&domain.User{}).
			Where("created_at >= ? AND created_at < ?", startOfDay, endOfDay).
			Count(&count).Error

		if err != nil {
			return nil, err
		}

		growth = append(growth, domain.GrowthData{
			Date:  startOfDay,
			Count: count,
		})
	}

	return growth, nil
}

func (r *adminRepository) GetEnrollmentGrowth(ctx context.Context, days int) ([]domain.GrowthData, error) {
	var growth []domain.GrowthData

	for i := days - 1; i >= 0; i-- {
		date := time.Now().AddDate(0, 0, -i)
		startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
		endOfDay := startOfDay.AddDate(0, 0, 1)

		var count int64
		err := r.db.WithContext(ctx).Model(&domain.Enrollment{}).
			Where("enrolled_at >= ? AND enrolled_at < ?", startOfDay, endOfDay).
			Count(&count).Error

		if err != nil {
			return nil, err
		}

		growth = append(growth, domain.GrowthData{
			Date:  startOfDay,
			Count: count,
		})
	}

	return growth, nil
}

func (r *adminRepository) GetPopularCourses(ctx context.Context, limit int) ([]domain.CourseStats, error) {
	var courses []domain.CourseStats

	// Fixed SQL query - use the correct table name
	err := r.db.WithContext(ctx).
		Model(&domain.Course{}).
		Select("courses.id as course_id, courses.title, " +
			"COUNT(enrollments.id) as enrollments, " +
			"COUNT(DISTINCT completions.id) as completions").
		Joins("LEFT JOIN enrollments ON enrollments.course_id = courses.id").
		Joins("LEFT JOIN completions ON completions.part_id IN (SELECT id FROM parts WHERE parts.course_id = courses.id)").
		Group("courses.id, courses.title").
		Order("enrollments DESC").
		Limit(limit).
		Find(&courses).Error

	return courses, err
}

func (r *adminRepository) LogAction(ctx context.Context, action *domain.AdminAction) error {
	// Ensure Details is not nil
	if action.Details == nil {
		action.Details = domain.JSONB{}
	}
	return r.db.WithContext(ctx).Create(action).Error
}
