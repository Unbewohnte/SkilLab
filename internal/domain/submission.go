package domain

import (
	"time"

	"github.com/google/uuid"
)

type SubmissionStatus string

const (
	StatusPending   SubmissionStatus = "pending"
	StatusRunning   SubmissionStatus = "running"
	StatusCompleted SubmissionStatus = "completed"
	StatusFailed    SubmissionStatus = "failed"
)

type TestResult struct {
	SubmissionID  uuid.UUID `gorm:"type:uuid;primaryKey"`
	TestCaseID    uuid.UUID `gorm:"type:uuid;primaryKey"`
	Passed        bool      `gorm:"not null"`
	Input         string    `gorm:"type:text"`
	Expected      string    `gorm:"type:text"`
	Actual        string    `gorm:"type:text"`
	ExecutionTime int64     `gorm:"not null"` // ms
	MemoryUsage   int       `gorm:"not null"` // KB
}

// Update GradeResult to use TestResult
type GradeResult struct {
	Passed        bool
	Score         int
	Details       []TestResult
	ExecutionTime int64 // ms
	MemoryUsage   int   // MB
}

type Submission struct {
	ID          uuid.UUID    `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	UserID      uuid.UUID    `gorm:"type:uuid;not null"`
	PartID      uuid.UUID    `gorm:"type:uuid;not null"`
	Code        string       `gorm:"type:text;not null"`
	Score       int          `gorm:"not null"`
	Passed      bool         `gorm:"not null"`
	Language    string       `gorm:"size:50;not null"`
	CreatedAt   time.Time    `gorm:"not null"`
	TestResults []TestResult `gorm:"foreignKey:SubmissionID"`
}
