package domain

import (
	"time"

	"github.com/google/uuid"
)

type PartDTO struct {
	ID      uuid.UUID `json:"id,omitempty"`
	Title   string    `json:"title"`
	Content string    `json:"content"`
	Order   int       `json:"order"`
	Type    PartType  `json:"type"`
}

type TestCaseDTO struct {
	ID             uuid.UUID `json:"id,omitempty"`
	Input          string    `json:"input"`
	ExpectedOutput string    `json:"expectedOutput"`
	Visible        bool      `json:"visible"`
}

type PartType string

const (
	PartTypeContent PartType = "content"
	PartTypeCoding  PartType = "coding"
	PartTypeQuiz    PartType = "quiz"
)

type QuestionType string

const (
	QuestionTypeMultipleChoice QuestionType = "multiple_choice"
	QuestionTypeText           QuestionType = "text"
)

// QuizQuestion represents a single question in a quiz
type QuizQuestion struct {
	ID        uuid.UUID    `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	PartID    uuid.UUID    `gorm:"type:uuid;not null"` // Foreign key to Part
	Question  string       `gorm:"type:text;not null"`
	Type      QuestionType `gorm:"type:varchar(20);not null"`
	Options   []QuizOption `gorm:"foreignKey:QuestionID;constraint:OnDelete:CASCADE"`
	CreatedAt time.Time    `gorm:"not null"`
	UpdatedAt time.Time    `gorm:"not null"`
}

// QuizOption represents a possible answer for a question
type QuizOption struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	QuestionID uuid.UUID `gorm:"type:uuid;not null"`
	Text       string    `gorm:"type:text;not null"`
	IsCorrect  bool      `gorm:"not null;default:false"`
	Order      int       `gorm:"not null;default:0"`
	CreatedAt  time.Time `gorm:"not null"`
}

// QuizSubmission represents a user's submission for a quiz
type QuizSubmission struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	UserID    uuid.UUID `gorm:"type:uuid;not null"`
	PartID    uuid.UUID `gorm:"type:uuid;not null"`
	Score     int       `gorm:"not null"`
	Passed    bool      `gorm:"not null"`
	CreatedAt time.Time `gorm:"not null"`
}

// QuizAnswer records a specific answer given by a user
type QuizAnswer struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	SubmissionID uuid.UUID `gorm:"type:uuid;not null"` // Foreign key to QuizSubmission
	QuestionID   uuid.UUID `gorm:"type:uuid;not null"`
	Answer       string    `gorm:"type:text;not null"`
	IsCorrect    bool      `gorm:"not null"`
}

type MediaType string

const (
	MediaTypeImage MediaType = "image"
	MediaTypeVideo MediaType = "video"
	MediaTypeAudio MediaType = "audio"
)

type PartMedia struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	PartID    uuid.UUID `gorm:"type:uuid;not null"`
	FileName  string    `gorm:"not null"`
	Data      []byte    `gorm:"type:bytea;not null"`
	MimeType  string    `gorm:"not null"`
	MediaType MediaType `gorm:"type:varchar(20);not null"`
	CreatedAt time.Time `gorm:"not null"`
}

type Part struct {
	ID            uuid.UUID      `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	CourseID      uuid.UUID      `gorm:"type:uuid;not null"` // Foreign key to Course
	Title         string         `gorm:"size:255;not null"`
	Content       string         `gorm:"type:text;not null"` // Markdown content
	Order         int            `gorm:"not null"`           // Order in the course
	TestCases     []TestCase     `gorm:"foreignKey:PartID;constraint:OnDelete:CASCADE"`
	CreatedAt     time.Time      `gorm:"not null"`
	UpdatedAt     time.Time      `gorm:"not null"`
	Files         []PartFile     `gorm:"foreignKey:PartID;constraint:OnDelete:CASCADE"`
	IsCompleted   bool           `gorm:"-" json:"isCompleted"` // Computed field
	Type          PartType       `gorm:"type:varchar(20);not null;default:'content'" json:"type"`
	Media         []PartMedia    `gorm:"foreignKey:PartID;constraint:OnDelete:CASCADE"`
	QuizQuestions []QuizQuestion `gorm:"foreignKey:PartID;constraint:OnDelete:CASCADE"`
}

type Completion struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	UserID      uuid.UUID `gorm:"type:uuid;not null"`
	PartID      uuid.UUID `gorm:"type:uuid;not null"`
	CompletedAt time.Time `gorm:"not null"`
	User        User      `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"` // For preloading
}

type CompletionStats struct {
	CompletionRate float64
	CompletedCount int64
	TotalUsers     int64
}

type PartFile struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	PartID    uuid.UUID `gorm:"type:uuid;not null"`
	FileName  string    `gorm:"not null"`
	Content   []byte    `gorm:"type:bytea;not null"`
	IsFixture bool      `gorm:"default:true"`
}

type TestCase struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	PartID         uuid.UUID `gorm:"type:uuid;not null"` // Foreign key to Part
	Input          string    `gorm:"type:text;not null"`
	ExpectedOutput string    `gorm:"type:text;not null"`
	Visible        bool      `gorm:"default:true"` // Whether students can see this test case
}
