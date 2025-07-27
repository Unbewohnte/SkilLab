package service

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/pkg/sandbox"
	"Unbewohnte/SkilLab/internal/repository"
	"context"
	"time"

	"github.com/google/uuid"
)

type CodeService struct {
	sandbox        *sandbox.DockerExecutor
	partRepo       repository.PartRepository
	submissionRepo repository.SubmissionRepository
}

func NewCodeService(sandbox *sandbox.DockerExecutor, partRepo repository.PartRepository, submissionRepo repository.SubmissionRepository) *CodeService {
	return &CodeService{
		sandbox:        sandbox,
		partRepo:       partRepo,
		submissionRepo: submissionRepo,
	}
}

func (s *CodeService) ExecuteCode(ctx context.Context, req domain.CodeExecutionRequest) (*domain.CodeExecutionResult, error) {
	// Get test cases
	part, err := s.partRepo.GetWithTestCases(ctx, req.PartID)
	if err != nil {
		return nil, err
	}

	// Execute in sandbox
	start := time.Now()
	results, err := s.sandbox.RunTests(ctx, req.Code, req.Language, part.TestCases, []sandbox.ExecutionFile{})
	execTime := time.Since(start).Milliseconds()

	// Handle sandbox errors
	if err != nil {
		return &domain.CodeExecutionResult{
			Error:         "Execution failed",
			ExecutionTime: execTime,
		}, nil
	}

	// Calculate passed status
	allPassed := true
	for _, result := range results {
		if !result.Passed {
			allPassed = false
			break
		}
	}

	// Record submission
	submission := &domain.Submission{
		UserID:    ctx.Value("userID").(uuid.UUID),
		PartID:    req.PartID,
		Code:      req.Code,
		Passed:    allPassed,
		CreatedAt: time.Now(),
	}
	if err := s.submissionRepo.Create(ctx, submission); err != nil {
		// Log error but continue
	}

	return &domain.CodeExecutionResult{
		Passed:        allPassed,
		Results:       results,
		ExecutionTime: execTime,
	}, nil
}
