package repository

import (
	"Unbewohnte/SkilLab/internal/domain"
	"context"

	"gorm.io/gorm"
)

type RoleRepository interface {
	GetByName(ctx context.Context, name string) (*domain.Role, error)
	Create(ctx context.Context, role domain.Role) (*domain.Role, error)
	Save(ctx context.Context, role domain.Role) error
}

type roleRepository struct {
	db *gorm.DB
}

func NewRoleRepository(db *gorm.DB) RoleRepository {
	return &roleRepository{db: db}
}

func (r *roleRepository) GetByName(ctx context.Context, name string) (*domain.Role, error) {
	var role domain.Role
	err := r.db.WithContext(ctx).Where("name = ?", name).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) Create(ctx context.Context, role domain.Role) (*domain.Role, error) {
	if role.Permissions == nil {
		role.Permissions = []string{}
	}

	err := r.db.WithContext(ctx).Create(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) Save(ctx context.Context, role domain.Role) error {
	return r.db.WithContext(ctx).Save(&role).Error
}
