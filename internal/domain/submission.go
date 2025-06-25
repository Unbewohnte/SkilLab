// package domain

// import (
// 	"time"

// 	"github.com/google/uuid"
// )

// type TestCaseResult struct {
// 	Passed         bool
// 	Input          string
// 	ExpectedOutput string
// 	ActualOutput   string
// }

// type Submission struct {
// 	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
// 	UserID    uuid.UUID `gorm:"type:uuid;not null"`
// 	PartID    uuid.UUID `gorm:"type:uuid;not null"`
// 	Code      string    `gorm:"type:text;not null"`
// 	Score     int       `gorm:"not null"`
// 	Passed    bool      `gorm:"not null"`
// 	CreatedAt time.Time `gorm:"not null"`
// }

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

// type Submission struct {
// 	ID            uuid.UUID        `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
// 	UserID        uuid.UUID        `gorm:"type:uuid;not null"`
// 	PartID        uuid.UUID        `gorm:"type:uuid;not null"`
// 	Language      string           `gorm:"not null"`
// 	Code          string           `gorm:"type:text;not null"`
// 	Status        SubmissionStatus `gorm:"not null;default:pending"`
// 	Passed        bool             `gorm:"not null;default:false"`
// 	ExecutionTime int64            `gorm:"not null;default:0"` // ms
// 	MemoryUsage   int64            `gorm:"not null;default:0"` // KB
// 	CreatedAt     time.Time        `gorm:"not null"`
// 	UpdatedAt     time.Time        `gorm:"not null"`
// 	TestResults   []TestResult     `gorm:"foreignKey:SubmissionID;constraint:OnDelete:CASCADE"`
// }

// type TestCaseResult struct {
// 	Passed         bool
// 	Input          string
// 	ExpectedOutput string
// 	ActualOutput   string
// }

type Submission struct {
	ID          uuid.UUID        `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	UserID      uuid.UUID        `gorm:"type:uuid;not null"`
	PartID      uuid.UUID        `gorm:"type:uuid;not null"`
	Code        string           `gorm:"type:text;not null"`
	Score       int              `gorm:"not null"`
	Passed      bool             `gorm:"not null"`
	Language    string           `gorm:"size:50;not null"`
	CreatedAt   time.Time        `gorm:"not null"`
	TestResults []TestCaseResult `gorm:"type:jsonb"` // Store detailed test results
}

type TestCaseResult struct {
	TestCaseID    uuid.UUID `json:"testCaseId"`
	Passed        bool      `json:"passed"`
	Input         string    `json:"input"`
	Expected      string    `json:"expected"`
	Actual        string    `json:"actual"`
	ExecutionTime int64     `json:"executionTime"` // ms
	MemoryUsage   int       `json:"memoryUsage"`   // KB
}

type GradeResult struct {
	Passed        bool
	Score         int
	Details       []TestCaseResult
	ExecutionTime int64 // ms
	MemoryUsage   int   // MB
}
