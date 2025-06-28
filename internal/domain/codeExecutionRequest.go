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
