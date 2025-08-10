package repository

import (
	"Unbewohnte/SkilLab/internal/domain"
	"context"
	"log"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PartRepository interface {
	UpdateCourseParts(ctx context.Context, courseID uuid.UUID, parts []domain.PartDTO) error
	GetByID(ctx context.Context, partID uuid.UUID) (*domain.Part, error)
	GetWithTestCases(ctx context.Context, partID uuid.UUID) (*domain.Part, error)
	GetWithTestCasesAndFiles(ctx context.Context, partID uuid.UUID) (*domain.Part, error)
	Delete(ctx context.Context, partID uuid.UUID) error
	GetCompletionStats(ctx context.Context, partID uuid.UUID) (*domain.CompletionStats, error)
	GetRecentCompletions(ctx context.Context, partID uuid.UUID, limit int) ([]domain.Completion, error)
	RecordCompletion(ctx context.Context, userID, partID uuid.UUID) error
	UpdatePartial(ctx context.Context, partID uuid.UUID, updates map[string]interface{}) error
	UpdateTestCases(ctx context.Context, partID uuid.UUID, testCases []domain.TestCase) error
	GetSubmissions(ctx context.Context, partID uuid.UUID, limit int) ([]domain.Submission, error)
	GetUserSubmissions(ctx context.Context, userID, partID uuid.UUID, limit int) ([]domain.Submission, error)
	DeleteAllTestCases(ctx context.Context, partID uuid.UUID) error
	AddPartFiles(ctx context.Context, partID uuid.UUID, files []domain.PartFile) error
	DeletePartFile(ctx context.Context, fileID uuid.UUID) error
	GetWithFiles(ctx context.Context, partID uuid.UUID) (*domain.Part, error)
	GetPartFile(ctx context.Context, fileID uuid.UUID) (*domain.PartFile, error)
}

type partRepository struct {
	db *gorm.DB
}

func NewPartRepository(db *gorm.DB) PartRepository {
	return &partRepository{db: db}
}

func (r *partRepository) GetSubmissions(
	ctx context.Context,
	partID uuid.UUID,
	limit int,
) ([]domain.Submission, error) {
	var submissions []domain.Submission
	err := r.db.WithContext(ctx).
		Where("part_id = ?", partID).
		Order("created_at DESC").
		Limit(limit).
		Find(&submissions).Error
	return submissions, err
}

func (r *partRepository) GetUserSubmissions(
	ctx context.Context,
	userID, partID uuid.UUID,
	limit int,
) ([]domain.Submission, error) {
	var submissions []domain.Submission
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND part_id = ?", userID, partID).
		Order("created_at DESC").
		Limit(limit).
		Find(&submissions).Error
	return submissions, err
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
			updates := map[string]interface{}{
				"title":   p.Title,
				"content": p.Content,
				"order":   p.Order,
				"type":    p.Type,
			}

			if p.ID != uuid.Nil {
				// Update existing part
				if err := tx.Model(&domain.Part{}).Where("id = ?", p.ID).Updates(updates).Error; err != nil {
					return err
				}

				// Handle test cases
				if p.Type == domain.PartTypeCoding {
					if err := r.updateTestCases(ctx, p.ID, p.TestCases); err != nil {
						return err
					}
				} else {
					if err := r.DeleteAllTestCases(ctx, p.ID); err != nil {
						return err
					}
				}
			} else {
				// Create new part
				newPart := domain.Part{
					CourseID: courseID,
					Title:    p.Title,
					Content:  p.Content,
					Order:    p.Order,
					Type:     p.Type,
				}
				if err := tx.Create(&newPart).Error; err != nil {
					return err
				}

				// Handle test cases for new coding parts
				if p.Type == domain.PartTypeCoding {
					for _, tc := range p.TestCases {
						newTestCase := domain.TestCase{
							ID:             uuid.New(),
							PartID:         newPart.ID,
							Input:          tc.Input,
							ExpectedOutput: tc.ExpectedOutput,
							Visible:        tc.Visible,
						}
						if err := tx.Create(&newTestCase).Error; err != nil {
							return err
						}
					}
				}
			}
		}
		return nil
	})
}

func (r *partRepository) GetByID(ctx context.Context, partID uuid.UUID) (*domain.Part, error) {
	var part domain.Part
	err := r.db.WithContext(ctx).First(&part, "id = ?", partID).Error
	if err != nil {
		return nil, err
	}
	return &part, nil
}

func (r *partRepository) GetWithTestCases(ctx context.Context, partID uuid.UUID) (*domain.Part, error) {
	var part domain.Part
	err := r.db.WithContext(ctx).
		Preload("TestCases").
		First(&part, "id = ?", partID).Error
	if err != nil {
		return nil, err
	}
	return &part, nil
}

func (r *partRepository) Delete(ctx context.Context, partID uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&domain.Part{}, "id = ?", partID).Error
}

func (r *partRepository) GetCompletionStats(ctx context.Context, partID uuid.UUID) (*domain.CompletionStats, error) {
	var stats domain.CompletionStats

	// Total users who have access to this part
	err := r.db.WithContext(ctx).
		Model(&domain.User{}).
		Joins("JOIN user_courses ON user_courses.user_id = users.id").
		Joins("JOIN courses ON courses.id = user_courses.course_id").
		Joins("JOIN parts ON parts.course_id = courses.id").
		Where("parts.id = ?", partID).
		Count(&stats.TotalUsers).Error
	if err != nil {
		return nil, err
	}

	// Users who completed this part
	err = r.db.WithContext(ctx).
		Model(&domain.Completion{}).
		Where("part_id = ?", partID).
		Count(&stats.CompletedCount).Error
	if err != nil {
		return nil, err
	}

	// Calculate completion rate
	if stats.TotalUsers > 0 {
		stats.CompletionRate = float64(stats.CompletedCount) / float64(stats.TotalUsers) * 100
	}

	return &stats, nil
}

func (r *partRepository) GetRecentCompletions(ctx context.Context, partID uuid.UUID, limit int) ([]domain.Completion, error) {
	var completions []domain.Completion
	err := r.db.WithContext(ctx).
		Preload("User").
		Where("part_id = ?", partID).
		Order("completed_at DESC").
		Limit(limit).
		Find(&completions).Error
	if err != nil {
		return nil, err
	}

	// Map to DTO
	var result []domain.Completion
	for _, c := range completions {
		result = append(result, domain.Completion{
			UserID:      c.User.ID, // Or first name if available
			CompletedAt: c.CompletedAt,
		})
	}

	return result, nil
}

func (r *partRepository) RecordCompletion(ctx context.Context, userID, partID uuid.UUID) error {
	// Check if already completed
	var count int64
	err := r.db.WithContext(ctx).
		Model(&domain.Completion{}).
		Where("user_id = ? AND part_id = ?", userID, partID).
		Count(&count).Error
	if err != nil {
		return err
	}

	if count > 0 {
		// Already completed - update timestamp
		return r.db.WithContext(ctx).
			Model(&domain.Completion{}).
			Where("user_id = ? AND part_id = ?", userID, partID).
			Update("completed_at", time.Now()).Error
	}

	// New completion
	completion := domain.Completion{
		UserID:      userID,
		PartID:      partID,
		CompletedAt: time.Now(),
	}
	return r.db.WithContext(ctx).Create(&completion).Error
}

func (r *partRepository) UpdatePartial(ctx context.Context, partID uuid.UUID, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).
		Model(&domain.Part{}).
		Where("id = ?", partID).
		Updates(updates).Error
}

func (r *partRepository) UpdateTestCases(ctx context.Context, partID uuid.UUID, testCases []domain.TestCase) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Get existing test cases for this part
		var existingTestCases []domain.TestCase
		if err := tx.Where("part_id = ?", partID).Find(&existingTestCases).Error; err != nil {
			return err
		}

		// Create maps for existing and new test cases
		existingMap := make(map[uuid.UUID]domain.TestCase)
		for _, tc := range existingTestCases {
			existingMap[tc.ID] = tc
		}

		newMap := make(map[uuid.UUID]domain.TestCase)
		for _, tc := range testCases {
			if tc.ID != uuid.Nil {
				newMap[tc.ID] = tc
			}
		}

		// Delete test cases that exist in DB but not in the new set
		for id, tc := range existingMap {
			if _, exists := newMap[id]; !exists {
				if err := tx.Delete(&tc).Error; err != nil {
					return err
				}
			}
		}

		// Update or create test cases
		for _, tc := range testCases {
			tc.PartID = partID

			if tc.ID != uuid.Nil {
				// Update existing test case
				if _, exists := existingMap[tc.ID]; exists {
					updates := map[string]interface{}{
						"input":           tc.Input,
						"expected_output": tc.ExpectedOutput,
						"visible":         tc.Visible,
					}
					if err := tx.Model(&domain.TestCase{}).
						Where("id = ?", tc.ID).
						Updates(updates).Error; err != nil {
						return err
					}
				}
			} else {
				// Create new test case
				tc.ID = uuid.New()
				if err := tx.Create(&tc).Error; err != nil {
					return err
				}
			}
		}

		return nil
	})
}

func (r *partRepository) DeleteAllTestCases(ctx context.Context, partID uuid.UUID) error {
	return r.db.WithContext(ctx).
		Where("part_id = ?", partID).
		Delete(&domain.TestCase{}).Error
}

func (r *partRepository) updateTestCases(ctx context.Context, partID uuid.UUID, testCases []domain.TestCaseDTO) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Delete existing test cases not in the update
		updatedIDs := make([]uuid.UUID, 0, len(testCases))
		for _, tc := range testCases {
			if tc.ID != uuid.Nil {
				updatedIDs = append(updatedIDs, tc.ID)
			}
		}

		if len(updatedIDs) > 0 {
			if err := tx.Where("part_id = ? AND id NOT IN ?", partID, updatedIDs).
				Delete(&domain.TestCase{}).Error; err != nil {
				return err
			}
		} else {
			if err := tx.Where("part_id = ?", partID).
				Delete(&domain.TestCase{}).Error; err != nil {
				return err
			}
		}

		// Update or create test cases
		for _, tc := range testCases {
			// Create new test case
			newTestCase := domain.TestCase{
				ID:             uuid.New(),
				PartID:         partID,
				Input:          tc.Input,
				ExpectedOutput: tc.ExpectedOutput,
				Visible:        tc.Visible,
			}
			log.Printf("AFTER: %+v", newTestCase)
			if err := tx.Create(&newTestCase).Error; err != nil {
				log.Printf("ERRRRR: %s", err)
				return err
			}
			// Set the new ID for frontend reference
			tc.ID = newTestCase.ID
		}
		return nil
	})
}

func (r *partRepository) AddPartFiles(
	ctx context.Context,
	partID uuid.UUID,
	files []domain.PartFile,
) error {
	if len(files) == 0 {
		return nil
	}

	// Create new UUIDs for each file
	for i := range files {
		files[i].ID = uuid.New()
	}

	return r.db.WithContext(ctx).Create(&files).Error
}

func (r *partRepository) DeletePartFile(
	ctx context.Context,
	fileID uuid.UUID,
) error {
	return r.db.WithContext(ctx).
		Delete(&domain.PartFile{}, "id = ?", fileID).Error
}

func (r *partRepository) GetWithTestCasesAndFiles(
	ctx context.Context,
	partID uuid.UUID,
) (*domain.Part, error) {
	var part domain.Part
	err := r.db.WithContext(ctx).
		Preload("TestCases").
		Preload("Files").
		First(&part, "id = ?", partID).Error
	if err != nil {
		return nil, err
	}
	return &part, nil
}

func (r *partRepository) GetWithFiles(ctx context.Context, partID uuid.UUID) (*domain.Part, error) {
	var part domain.Part
	err := r.db.WithContext(ctx).
		Preload("Files").
		First(&part, "id = ?", partID).Error
	if err != nil {
		return nil, err
	}
	return &part, nil
}

func (r *partRepository) GetPartFile(
	ctx context.Context,
	fileID uuid.UUID,
) (*domain.PartFile, error) {
	var file domain.PartFile
	err := r.db.WithContext(ctx).
		First(&file, "id = ?", fileID).Error
	if err != nil {
		return nil, err
	}
	return &file, nil
}
