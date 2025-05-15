package repository

import (
	"Unbewohnte/SkilLab/internal/domain"
	"context"

	"gorm.io/gorm"
)

// func AssignRole(db *gorm.DB, userID uuid.UUID, roleName string) error {
// 	var role domain.Role
// 	if err := db.Where("name = ?", roleName).First(&role).Error; err != nil {
// 		return err
// 	}

// 	return db.Model(&domain.User{ID: userID}).
// 		Association("Roles").
// 		Append(&role)
// }

// func HasPermission(db *gorm.DB, userID uuid.UUID, permission string) (bool, error) {
// 	var user domain.User
// 	err := db.Preload("Roles").Where("id = ?", userID).First(&user).Error
// 	if err != nil {
// 		return false, err
// 	}

// 	for _, role := range user.Roles {
// 		var permissions []string
// 		json.Unmarshal(role.Permissions, &permissions)

// 		for _, p := range permissions {
// 			if p == permission {
// 				return true, nil
// 			}
// 		}
// 	}

// 	return false, nil
// }

type RoleRepository interface {
	GetByName(ctx context.Context, name string) (*domain.Role, error)
	Create(ctx context.Context, role domain.Role) (*domain.Role, error)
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
	err := r.db.WithContext(ctx).Create(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}
