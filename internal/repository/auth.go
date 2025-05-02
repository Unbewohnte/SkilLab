package repository

import (
	"Unbewohnte/SkilLab/internal/domain"
	"context"

	"github.com/jmoiron/sqlx"
)

type AuthRepository interface {
	CreateUser(ctx context.Context, user *domain.User) error
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
	UpdateUser(ctx context.Context, user *domain.User) error
}

type PostgresAuthRepo struct {
	db *sqlx.DB
}

func NewAuthRepository(db *sqlx.DB) *PostgresAuthRepo {
	return &PostgresAuthRepo{db: db}
}

func (r *PostgresAuthRepo) CreateUser(ctx context.Context, user *domain.User) error {
	query := `
        INSERT INTO users (id, email, password_hash, created_at, updated_at, is_active, is_premium)
        VALUES (:id, :email, :password_hash, :created_at, :updated_at, :is_active, :is_premium)`

	_, err := r.db.NamedExecContext(ctx, query, user)
	return err
}

func (r *PostgresAuthRepo) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	query := `SELECT * FROM users WHERE email = $1`
	err := r.db.GetContext(ctx, &user, query, email)
	return &user, err
}

func (r *PostgresAuthRepo) UpdateUser(ctx context.Context, user *domain.User) error {
	// Implement update logic
	query := `UPDATE users SET email = :email, password_hash = :password_hash WHERE id = :id`
	_, err := r.db.NamedExecContext(ctx, query, user)
	return err
}
