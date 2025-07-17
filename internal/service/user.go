package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"time"

	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/pkg/jwt"
	"Unbewohnte/SkilLab/internal/repository"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	UserRepo     repository.UserRepository
	RoleRepo     repository.RoleRepository
	TokenManager *jwt.TokenManager
}

func NewUserService(userRepo repository.UserRepository, roleRepo repository.RoleRepository, tm *jwt.TokenManager) *UserService {
	return &UserService{
		UserRepo:     userRepo,
		RoleRepo:     roleRepo,
		TokenManager: tm,
	}
}

func (s *UserService) Register(ctx context.Context, req *domain.RegisterRequest) (*domain.User, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	if _, err := mail.ParseAddress(req.Email); err != nil {
		return nil, err
	}

	user := &domain.User{
		ID:           uuid.New(),
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
		IsActive:     true,
		IsPremium:    false,
	}

	if user, err = s.UserRepo.Create(ctx, *user); err != nil {
		return nil, err
	}

	// Assign member role
	memberRole, err := s.RoleRepo.GetByName(ctx, "member")
	if err != nil {
		return nil, fmt.Errorf("failed to assign default role: %w", err)
	}

	if err := s.UserRepo.AddRole(ctx, user.ID, memberRole.ID); err != nil {
		return nil, fmt.Errorf("failed to assign default role: %w", err)
	}

	return user, nil
}

func (s *UserService) Login(ctx context.Context, req *domain.LoginRequest) (*domain.AuthToken, error) {
	user, err := s.UserRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	return s.TokenManager.GenerateTokens(user)
}

func (s *UserService) RefreshToken(ctx context.Context, refreshToken string) (*domain.AuthToken, error) {
	return s.TokenManager.RefreshTokens(refreshToken)
}

func (s *UserService) VerifyPassword(hashedPassword, plainPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword))
	return err == nil
}

func (s *UserService) HashPassword(plainPassword string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedBytes), nil
}

func (s *UserService) GetUserStatistics(ctx context.Context, userID uuid.UUID) (*domain.UserStatistics, error) {
	coursesCreated, err := s.UserRepo.CountCoursesCreated(ctx, userID)
	if err != nil {
		return nil, err
	}

	partsCompleted, err := s.UserRepo.CountPartsCompleted(ctx, userID)
	if err != nil {
		return nil, err
	}

	submissionsCount, err := s.UserRepo.CountSubmissions(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &domain.UserStatistics{
		CoursesCreated:   coursesCreated,
		PartsCompleted:   partsCompleted,
		SubmissionsCount: submissionsCount,
	}, nil
}
