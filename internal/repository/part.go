package repository

import (
	"Unbewohnte/SkilLab/internal/domain"
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PartRepository interface {
	UpdateCourseParts(ctx context.Context, courseID uuid.UUID, parts []domain.PartDTO) error
}

type partRepository struct {
	db *gorm.DB
}

func NewPartRepository(db *gorm.DB) PartRepository {
	return &partRepository{db: db}
}

func (r *partRepository) UpdateCourseParts(ctx context.Context, courseID uuid.UUID, parts []domain.PartDTO) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Delete existing parts not in the update
		updatedIDs := make([]uuid.UUID, 0, len(parts))
		for _, p := range parts {
			if p.ID != uuid.Nil {
				updatedIDs = append(updatedIDs, p.ID)
			}
		}

		if err := tx.Where("course_id = ? AND id NOT IN ?", courseID, updatedIDs).
			Delete(&domain.Part{}).Error; err != nil {
			return err
		}

		// Update or create parts
		for _, p := range parts {
			if p.ID != uuid.Nil {
				// Update existing part
				if err := tx.Model(&domain.Part{}).Where("id = ?", p.ID).
					Updates(map[string]interface{}{
						"title":   p.Title,
						"content": p.Content,
						"order":   p.Order,
					}).Error; err != nil {
					return err
				}
			} else {
				// Create new part
				newPart := domain.Part{
					CourseID: courseID,
					Title:    p.Title,
					Content:  p.Content,
					Order:    p.Order,
				}
				if err := tx.Create(&newPart).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}
