package repository

import (
	"Unbewohnte/SkilLab/internal/domain"
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PartMediaRepository interface {
	Create(ctx context.Context, media *domain.PartMedia) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.PartMedia, error)
	GetByPartID(ctx context.Context, partID uuid.UUID) ([]domain.PartMedia, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Update(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error
}

type partMediaRepository struct {
	db *gorm.DB
}

func NewPartMediaRepository(db *gorm.DB) PartMediaRepository {
	return &partMediaRepository{db: db}
}

func (r *partMediaRepository) Create(ctx context.Context, media *domain.PartMedia) error {
	return r.db.WithContext(ctx).Create(media).Error
}

func (r *partMediaRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.PartMedia, error) {
	var media domain.PartMedia
	err := r.db.WithContext(ctx).First(&media, "id = ?", id).Error
	return &media, err
}

func (r *partMediaRepository) GetByPartID(ctx context.Context, partID uuid.UUID) ([]domain.PartMedia, error) {
	var media []domain.PartMedia
	err := r.db.WithContext(ctx).Where("part_id = ?", partID).Find(&media).Error
	return media, err
}

func (r *partMediaRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&domain.PartMedia{}, "id = ?", id).Error
}

func (r *partMediaRepository) Update(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).
		Model(&domain.PartMedia{}).
		Where("id = ?", id).
		Updates(updates).Error
}
