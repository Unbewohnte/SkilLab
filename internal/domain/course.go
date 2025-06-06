package domain

import (
	"time"

	"github.com/google/uuid"
)

type Course struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	CreatorID uuid.UUID `gorm:"type:uuid;not null"` // Foreign key to User
	Title     string    `gorm:"size:255;not null"`
	Thumbnail string    `gorm:"size:512"` // URL to thumbnail image
	Summary   string    `gorm:"type:text;not null"`
	Public    bool      `gorm:"default:false"`
	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
	Parts     []Part    `gorm:"foreignKey:CourseID;constraint:OnDelete:CASCADE"`
}

type UpdateCourseRequest struct {
	Title     string    `json:"title"`
	Summary   string    `json:"summary"`
	Thumbnail string    `json:"thumbnail"`
	Public    bool      `json:"public"`
	Parts     []PartDTO `json:"parts"` 
}

type PartDTO struct {
	ID      uuid.UUID `json:"id,omitempty"`
	Title   string    `json:"title"`
	Content string    `json:"content"`
	Order   int       `json:"order"`
}

type Part struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	CourseID  uuid.UUID  `gorm:"type:uuid;not null"` // Foreign key to Course
	Title     string     `gorm:"size:255;not null"`
	Content   string     `gorm:"type:text;not null"` // Markdown content
	Order     int        `gorm:"not null"`           // Order in the course
	TestCases []TestCase `gorm:"foreignKey:PartID;constraint:OnDelete:CASCADE"`
	CreatedAt time.Time  `gorm:"not null"`
	UpdatedAt time.Time  `gorm:"not null"`
}

type TestCase struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	PartID         uuid.UUID `gorm:"type:uuid;not null"` // Foreign key to Part
	Input          string    `gorm:"type:text;not null"`
	ExpectedOutput string    `gorm:"type:text;not null"`
	Visible        bool      `gorm:"default:true"` // Whether students can see this test case
}
