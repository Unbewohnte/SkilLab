package repository

import (
	"Unbewohnte/SkilLab/internal/domain"
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CourseRepository interface {
	Create(ctx context.Context, course *domain.Course) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Course, error)
	GetAll(ctx context.Context) ([]domain.Course, error)
	GetAllPublic(ctx context.Context) ([]domain.Course, error)
	GetByCreator(ctx context.Context, creatorID uuid.UUID) ([]domain.Course, error)
	Update(ctx context.Context, course *domain.Course) error
	Delete(ctx context.Context, id uuid.UUID) error
	UpdatePartial(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error
	GetPublicPaginated(ctx context.Context, offset, limit int) ([]domain.Course, error)
	CountPublic(ctx context.Context) (int64, error)
	GetByCreatorPaginated(ctx context.Context, userID uuid.UUID, offset, limit int) ([]domain.Course, error)
	CountByCreator(ctx context.Context, userID uuid.UUID) (int64, error)
	UpsertTags(ctx context.Context, tags []string) ([]domain.Tag, error)
	ReplaceTags(ctx context.Context, course *domain.Course, tags []domain.Tag) error
	AddFile(ctx context.Context, courseID uuid.UUID, file *domain.CourseFile) error
	UpdateFile(ctx context.Context, fileID uuid.UUID, updates map[string]interface{}) error
	DeleteFile(ctx context.Context, fileID uuid.UUID) error
	GetFileByID(ctx context.Context, fileID uuid.UUID) (*domain.CourseFile, error)
	GetCourseFiles(ctx context.Context, courseID uuid.UUID) ([]domain.CourseFile, error)
	AddThumbnail(ctx context.Context, courseID uuid.UUID, thumbnail *domain.Thumbnail) error
	GetThumbnail(ctx context.Context, courseID uuid.UUID) (*domain.Thumbnail, error)
	UpdateThumbnail(ctx context.Context, courseID uuid.UUID, thumbnail *domain.Thumbnail) error
	DeleteThumbnail(ctx context.Context, courseID uuid.UUID) error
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

func (r *courseRepository) UpdatePartial(ctx context.Context, courseID uuid.UUID, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).
		Model(&domain.Course{}).
		Where("id = ?", courseID).
		Updates(updates).Error
}

func (r *courseRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Course, error) {
	var course domain.Course
	err := r.db.WithContext(ctx).
		Preload("Parts").
		Preload("Tags").
		Preload("Files").
		Preload("Thumbnail").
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
		Preload("Tags").
		Find(&courses).Error
	return courses, err
}

func (r *courseRepository) GetAll(ctx context.Context) ([]domain.Course, error) {
	var courses []domain.Course
	err := r.db.WithContext(ctx).
		Preload("Parts").
		Preload("Tags").
		Order("created_at DESC").
		Find(&courses).Error

	return courses, err
}

func (r *courseRepository) GetByCreator(ctx context.Context, creatorID uuid.UUID) ([]domain.Course, error) {
	var courses []domain.Course
	err := r.db.WithContext(ctx).
		Where("creator_id = ?", creatorID).
		Preload("Parts").
		Preload("Tags").
		Find(&courses).Error
	return courses, err
}

func (r *courseRepository) Update(ctx context.Context, course *domain.Course) error {
	return r.db.WithContext(ctx).Save(course).Error
}

func (r *courseRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// First, clear the many-to-many relationship with tags
		if err := tx.Exec("DELETE FROM course_tags WHERE course_id = ?", id).Error; err != nil {
			return err
		}

		// Then delete the course
		return tx.Delete(&domain.Course{}, id).Error
	})
}

func (r *courseRepository) CountByCreator(ctx context.Context, userID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&domain.Course{}).
		Where("creator_id = ?", userID).
		Count(&count).Error
	return count, err
}

func (r *courseRepository) CountPublic(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&domain.Course{}).
		Where("public = ?", true).
		Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("failed to count public courses: %w", err)
	}
	return count, nil
}

func (r *courseRepository) GetPublicPaginated(ctx context.Context, offset, limit int) ([]domain.Course, error) {
	var courses []domain.Course
	err := r.db.WithContext(ctx).
		Where("public = ?", true).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Preload("Parts").
		Preload("Tags").
		Find(&courses).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get paginated public courses: %w", err)
	}
	return courses, nil
}

func (r *courseRepository) GetByCreatorPaginated(ctx context.Context, userID uuid.UUID, offset, limit int) ([]domain.Course, error) {
	var courses []domain.Course
	err := r.db.WithContext(ctx).
		Where("creator_id = ?", userID).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Preload("Parts").
		Preload("Tags").
		Find(&courses).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get paginated user courses: %w", err)
	}
	return courses, nil
}

func (r *courseRepository) UpsertTags(ctx context.Context, tagNames []string) ([]domain.Tag, error) {
	var tags []domain.Tag
	return tags, r.db.Transaction(func(tx *gorm.DB) error {
		for _, name := range tagNames {
			var tag domain.Tag
			result := tx.WithContext(ctx).Where("name = ?", name).First(&tag)

			if result.Error != nil {
				if errors.Is(result.Error, gorm.ErrRecordNotFound) {
					// Create new tag if not exists
					tag = domain.Tag{
						ID:   uuid.New(),
						Name: name,
					}
					if err := tx.WithContext(ctx).Create(&tag).Error; err != nil {
						return err
					}
				} else {
					return result.Error
				}
			}
			tags = append(tags, tag)
		}
		return nil
	})
}

func (r *courseRepository) ReplaceTags(ctx context.Context, course *domain.Course, tags []domain.Tag) error {
	return r.db.WithContext(ctx).Model(course).Association("Tags").Replace(tags)
}

func (r *courseRepository) AddFile(ctx context.Context, courseID uuid.UUID, file *domain.CourseFile) error {
	file.CourseID = courseID
	return r.db.WithContext(ctx).Create(file).Error
}

func (r *courseRepository) UpdateFile(ctx context.Context, fileID uuid.UUID, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).
		Model(&domain.CourseFile{}).
		Where("id = ?", fileID).
		Updates(updates).Error
}

func (r *courseRepository) DeleteFile(ctx context.Context, fileID uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&domain.CourseFile{}, "id = ?", fileID).Error
}

func (r *courseRepository) GetFileByID(ctx context.Context, fileID uuid.UUID) (*domain.CourseFile, error) {
	var file domain.CourseFile
	err := r.db.WithContext(ctx).First(&file, "id = ?", fileID).Error
	return &file, err
}

func (r *courseRepository) GetCourseFiles(ctx context.Context, courseID uuid.UUID) ([]domain.CourseFile, error) {
	var files []domain.CourseFile
	err := r.db.WithContext(ctx).
		Where("course_id = ?", courseID).
		Find(&files).Error
	return files, err
}

func (r *courseRepository) AddThumbnail(ctx context.Context, courseID uuid.UUID, thumbnail *domain.Thumbnail) error {
	thumbnail.CourseID = courseID
	return r.db.WithContext(ctx).Create(thumbnail).Error
}

func (r *courseRepository) GetThumbnail(ctx context.Context, courseID uuid.UUID) (*domain.Thumbnail, error) {
	var thumbnail domain.Thumbnail
	err := r.db.WithContext(ctx).First(&thumbnail, "course_id = ?", courseID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &thumbnail, err
}

func (r *courseRepository) UpdateThumbnail(ctx context.Context, courseID uuid.UUID, thumbnail *domain.Thumbnail) error {
	return r.db.WithContext(ctx).Model(&domain.Thumbnail{}).
		Where("course_id = ?", courseID).
		Updates(thumbnail).Error
}

func (r *courseRepository) DeleteThumbnail(ctx context.Context, courseID uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&domain.Thumbnail{}, "course_id = ?", courseID).Error
}
