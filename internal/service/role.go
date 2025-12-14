package service

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/repository"
	"context"

	"github.com/google/uuid"
)

type RoleService struct {
	roleRepo repository.RoleRepository
}

func NewRoleService(roleRepo repository.RoleRepository) *RoleService {
	return &RoleService{
		roleRepo: roleRepo,
	}
}

func (s *RoleService) GetAllRoles(ctx context.Context) ([]domain.Role, error) {
	return s.roleRepo.GetAllRoles(ctx)
}

func (s *RoleService) CreateRole(ctx context.Context, name string, permissions []string) (*domain.Role, error) {
	role := domain.Role{
		Name:        name,
		Permissions: permissions,
	}
	return s.roleRepo.Create(ctx, role)
}

func (s *RoleService) GetRoleByID(ctx context.Context, id uuid.UUID) (*domain.Role, error) {
	return s.roleRepo.GetByID(ctx, id)
}
