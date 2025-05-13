package domain

import (
	"time"

	"github.com/google/uuid"
)

// Role model
type Role struct {
	ID        uuid.UUID `gorm:"id" json:"id"`
	Name      string    `gorm:"name" json:"name"`
	CreatedAt time.Time `gorm:"created_at" json:"created_at"`
	UpdatedAt time.Time `gorm:"updated_at" json:"updated_at"`
}
