package domain

import (
	"time"

	"github.com/google/uuid"
)

type GradeResult struct {
	Passed        bool
	Score         int
	Details       []TestCaseResult
	ExecutionTime int64 // ms
	MemoryUsage   int   // MB
}

type TestCaseResult struct {
	Passed         bool
	Input          string
	ExpectedOutput string
	ActualOutput   string
}

type Submission struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	UserID    uuid.UUID `gorm:"type:uuid;not null"`
	PartID    uuid.UUID `gorm:"type:uuid;not null"`
	Code      string    `gorm:"type:text;not null"`
	Score     int       `gorm:"not null"`
	Passed    bool      `gorm:"not null"`
	CreatedAt time.Time `gorm:"not null"`
}
