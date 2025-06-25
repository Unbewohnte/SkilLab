package domain

import "github.com/google/uuid"

type CodeExecutionRequest struct {
	Language string    `json:"language" binding:"required"`
	Code     string    `json:"code" binding:"required"`
	PartID   uuid.UUID `json:"partId" binding:"required"`
}

type CodeExecutionResult struct {
	ID            uuid.UUID    `json:"id"`
	Passed        bool         `json:"passed"`
	Results       []TestResult `json:"results"`
	ExecutionTime int64        `json:"executionTime"` // ms
	MemoryUsage   int64        `json:"memoryUsage"`   // KB
	Error         string       `json:"error,omitempty"`
}

type TestResult struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	SubmissionID uuid.UUID `gorm:"type:uuid;not null"`
	TestCaseID   uuid.UUID `gorm:"type:uuid;not null"`
	Passed       bool      `gorm:"not null"`
	Output       string    `gorm:"type:text"`
	Error        string    `gorm:"type:text"`
	Duration     int       `gorm:"not null"` // milliseconds
}
