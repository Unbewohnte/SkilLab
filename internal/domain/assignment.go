package domain

import (
	"time"

	"github.com/google/uuid"
)

type CodeProblem struct {
	ID          uuid.UUID         `json:"id"`
	Languages   []string          `json:"languages"`
	StarterCode map[string]string `json:"starter_code"` // language -> code
	TestCases   []TestCase        `json:"test_cases"`
	TimeLimit   time.Duration     `json:"time_limit"`
	MemoryLimit int64             `json:"memory_limit"`
}
