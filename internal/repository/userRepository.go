package repository

import (
	"Unbewohnte/SkilLab/internal/domain"

	"github.com/jmoiron/sqlx"
)

type UserRepository interface {
	Create(user *domain.User) error
	GetByEmail(email string) (*domain.User, error)
	SaveCodeSubmission(submission *domain.CodeSubmission) error
}

type PostgresUserRepo struct {
	db *sqlx.DB
}

func (r *PostgresUserRepo) Create(user *domain.User) error {
	query := `INSERT INTO users (...) VALUES (...)`
	return r.db.Get(user, query)
}
