package repository

import (
	"Unbewohnte/SkilLab/internal/domain"

	"gorm.io/gorm"
)

type UserRepository interface {
	Create(user *domain.User) error
	GetByEmail(email string) (*domain.User, error)
	SaveCodeSubmission(submission *domain.CodeSubmission) error
}

type PostgresUserRepo struct {
	db *gorm.DB
}

func (r *PostgresUserRepo) Create(user *domain.User) error {
	return r.db.Create(user).Error
}

// Implement other methods using GORM syntax...
