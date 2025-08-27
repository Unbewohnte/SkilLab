package service

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/repository"
	"context"
	"time"

	"github.com/google/uuid"
)

type AdminService struct {
	adminRepo repository.AdminRepository
	userRepo  repository.UserRepository
}

func NewAdminService(adminRepo repository.AdminRepository, userRepo repository.UserRepository) *AdminService {
	return &AdminService{
		adminRepo: adminRepo,
		userRepo:  userRepo,
	}
}

func (s *AdminService) GetStats(ctx context.Context) (*domain.AdminStats, error) {
	return s.adminRepo.GetStats(ctx)
}

func (s *AdminService) GetRecentActivities(ctx context.Context, limit int) ([]domain.AdminAction, error) {
	return s.adminRepo.GetRecentActivities(ctx, limit)
}

func (s *AdminService) LogAction(ctx context.Context, userID uuid.UUID, req domain.AdminLogRequest) error {
	// Ensure Details is not nil
	if req.Details == nil {
		req.Details = domain.JSONB{}
	}

	action := &domain.AdminAction{
		ID:         uuid.New(),
		UserID:     userID,
		Action:     req.Action,
		TargetID:   req.TargetID,
		TargetType: req.TargetType,
		Details:    req.Details,
		CreatedAt:  time.Now(),
	}
	return s.adminRepo.LogAction(ctx, action)
}

func (s *AdminService) GetUserGrowth(ctx context.Context, days int) ([]domain.GrowthData, error) {
	return s.adminRepo.GetUserGrowth(ctx, days)
}

func (s *AdminService) GetEnrollmentGrowth(ctx context.Context, days int) ([]domain.GrowthData, error) {
	return s.adminRepo.GetEnrollmentGrowth(ctx, days)
}
