package repository

import (
	"Unbewohnte/SkilLab/internal/domain"
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// type CourseRepository interface {
// 	Create(ctx context.Context, course domain.Course) (*domain.Course, error)
// 	GetByID(ctx context.Context, id uuid.UUID) (*domain.Course, error)
// 	GetByCreator(ctx context.Context, creatorID uuid.UUID) ([]domain.Course, error)
// 	Update(ctx context.Context, course domain.Course) (*domain.Course, error) // New method
// }

// type courseRepository struct {
// 	db *gorm.DB
// }

// func NewCourseRepository(db *gorm.DB) CourseRepository {
// 	return &courseRepository{db: db}
// }

// func (r *courseRepository) Create(ctx context.Context, course domain.Course) (*domain.Course, error) {
// 	err := r.db.WithContext(ctx).Create(&course).Error
// 	if err != nil {
// 		return nil, err
// 	}
// 	return &course, nil
// }

// func (r *courseRepository) Update(ctx context.Context, course domain.Course) (*domain.Course, error) {
// 	err := r.db.WithContext(ctx).Save(&course).Error
// 	if err != nil {
// 		return nil, err
// 	}
// 	return &course, nil
// }

// func (r *courseRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Course, error) {
// 	var course domain.Course
// 	err := r.db.WithContext(ctx).First(&course, "id = ?", id).Error
// 	if err != nil {
// 		return nil, err
// 	}
// 	return &course, nil
// }

// func (r *courseRepository) GetByCreator(ctx context.Context, creatorID uuid.UUID) ([]domain.Course, error) {
// 	var courses []domain.Course
// 	err := r.db.WithContext(ctx).Where("creator_id = ?", creatorID).Find(&courses).Error
// 	if err != nil {
// 		return nil, err
// 	}
// 	return courses, nil
// }

type CourseRepository interface {
	Create(ctx context.Context, course *domain.Course) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Course, error)
	GetAllPublic(ctx context.Context) ([]domain.Course, error)
	GetByCreator(ctx context.Context, creatorID uuid.UUID) ([]domain.Course, error)
	Update(ctx context.Context, course *domain.Course) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type courseRepository struct {
	db *gorm.DB
}

func NewCourseRepository(db *gorm.DB) CourseRepository {
	return &courseRepository{db: db}
}

func (r *courseRepository) Create(ctx context.Context, course *domain.Course) error {
	return r.db.WithContext(ctx).Create(course).Error
}

// func (r *courseRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Course, error) {
// 	var course domain.Course
// 	err := r.db.WithContext(ctx).
// 		Preload("Parts").
// 		Preload("Parts.TestCases").
// 		First(&course, "id = ?", id).Error
// 	if errors.Is(err, gorm.ErrRecordNotFound) {
// 		return nil, errors.New("course not found")
// 	}
// 	return &course, err
// }

func (r *courseRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Course, error) {
	var course domain.Course
	err := r.db.WithContext(ctx).
		Preload("Parts").
		First(&course, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("course not found")
	}
	return &course, err
}

func (r *courseRepository) GetAllPublic(ctx context.Context) ([]domain.Course, error) {
	var courses []domain.Course
	err := r.db.WithContext(ctx).
		Where("public = ?", true).
		Preload("Parts").
		Find(&courses).Error
	return courses, err
}

func (r *courseRepository) GetByCreator(ctx context.Context, creatorID uuid.UUID) ([]domain.Course, error) {
	var courses []domain.Course
	err := r.db.WithContext(ctx).
		Where("creator_id = ?", creatorID).
		Preload("Parts").
		Find(&courses).Error
	return courses, err
}

func (r *courseRepository) Update(ctx context.Context, course *domain.Course) error {
	return r.db.WithContext(ctx).Save(course).Error
}

func (r *courseRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&domain.Course{}, id).Error
}
