package domain

import (
	"github.com/google/uuid"
	"github.com/lib/pq"
)

// Role model
type Role struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	Name        string         `gorm:"uniqueIndex;size:50;not null"`
	Permissions pq.StringArray `gorm:"type:text[];not null;default:'{}'"`
}

type UserRole struct {
	UserID uuid.UUID `gorm:"type:uuid;primaryKey"`
	RoleID uuid.UUID `gorm:"type:uuid;primaryKey"`
}
