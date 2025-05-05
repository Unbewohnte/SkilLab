package service

import (
	"Unbewohnte/SkilLab/internal/domain"
	"context"
)

type CourseService struct{}

func (cs *CourseService) GetCourse(ctx context.Context, courseID string) (*domain.Course, error) {
	return nil, nil
}
