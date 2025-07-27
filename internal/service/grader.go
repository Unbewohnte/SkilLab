package service

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/pkg/sandbox"
	"context"
	"time"
)

type GraderService interface {
	GradeSolution(
		ctx context.Context,
		code string,
		lang string,
		testCases []domain.TestCase,
		files []sandbox.ExecutionFile, // Add this parameter
	) (*domain.GradeResult, error)
}

type Grader struct {
	sandbox *sandbox.DockerExecutor
}

func NewGraderService(sandbox *sandbox.DockerExecutor) GraderService {
	return &Grader{sandbox: sandbox}
}

func (g *Grader) GradeSolution(
	ctx context.Context,
	code string,
	lang string,
	testCases []domain.TestCase,
	files []sandbox.ExecutionFile,
) (*domain.GradeResult, error) {
	start := time.Now()

	// Execute tests in sandbox
	testResults, err := g.sandbox.RunTests(ctx, code, lang, testCases, files)
	if err != nil {
		return nil, err
	}

	// Calculate score and passed status
	passed := true
	score := 0
	maxMemory := 0

	for _, result := range testResults {
		if result.Passed {
			score++
		} else {
			passed = false
		}

		if result.MemoryUsage > maxMemory {
			maxMemory = result.MemoryUsage
		}
	}

	// Convert max memory to MB
	memoryUsageMB := maxMemory / 1024
	if maxMemory%1024 != 0 {
		memoryUsageMB++
	}

	return &domain.GradeResult{
		Passed:        passed,
		Score:         score,
		Details:       testResults,
		ExecutionTime: time.Since(start).Milliseconds(),
		MemoryUsage:   memoryUsageMB,
	}, nil
}
