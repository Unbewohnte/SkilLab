package service

import (
	"Unbewohnte/SkilLab/internal/domain"
	"context"
)

// GraderService interface
type GraderService interface {
	GradeSolution(ctx context.Context, code string, testCases []domain.TestCase) (*domain.GradeResult, error)
}

type grader struct {
}

func NewGraderService() GraderService {
	return &grader{}
}

func (g *grader) GradeSolution(ctx context.Context, code string, testCases []domain.TestCase) (*domain.GradeResult, error) {
	return nil, nil
}
