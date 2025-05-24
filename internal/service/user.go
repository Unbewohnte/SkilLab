package service

import (
	"context"
	"errors"
	"net/mail"
	"time"

	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/pkg/jwt"
	"Unbewohnte/SkilLab/internal/repository"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	Repo         repository.UserRepository
	TokenManager *jwt.TokenManager
}

func NewUserService(repo repository.UserRepository, tm *jwt.TokenManager) *UserService {
	return &UserService{Repo: repo, TokenManager: tm}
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

	if _, err := s.Repo.Create(ctx, *user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) Login(ctx context.Context, req *domain.LoginRequest) (*domain.AuthToken, error) {
	user, err := s.Repo.GetByEmail(ctx, req.Email)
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
