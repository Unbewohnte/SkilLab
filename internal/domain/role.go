package domain

import (
	"github.com/google/uuid"
)

// Role model
type Role struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	Name        string    `gorm:"uniqueIndex;size:50;not null"`
	Permissions []string  `gorm:"type:jsonb;not null"`
}

type UserRole struct {
	UserID uuid.UUID `gorm:"type:uuid;primaryKey"`
	RoleID uuid.UUID `gorm:"type:uuid;primaryKey"`
}
