package service

import (
	"context"
	"errors"
	"time"

	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/pkg/jwt"
	"Unbewohnte/SkilLab/internal/repository"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	repo         repository.AuthRepository
	tokenManager *jwt.TokenManager
}

// // Change handler to accept pointer receiver
// func NewAuthHandler(authService *AuthService) *AuthHandler {
// 	return &AuthHandler{authService: authService}
// }

func NewAuthService(repo repository.AuthRepository, tm *jwt.TokenManager) *AuthService {
	return &AuthService{repo: repo, tokenManager: tm}
}

func (s *AuthService) Register(ctx context.Context, req *domain.RegisterRequest) (*domain.User, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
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

	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *AuthService) Login(ctx context.Context, req *domain.LoginRequest) (*domain.AuthToken, error) {
	user, err := s.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	return s.tokenManager.GenerateTokens(user)
}

// func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*domain.AuthToken, error) {
// 	return s.tokenManager.RefreshTokens(refreshToken)
// }
