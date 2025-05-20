package domain

import (
	"time"

	"github.com/google/uuid"
)

// type User struct {
// 	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
// 	Email        string    `gorm:"uniqueIndex;not null"`
// 	PasswordHash string    `gorm:"column:password_hash;not null"`
// 	CreatedAt    time.Time `gorm:"column:created_at"`
// 	UpdatedAt    time.Time `gorm:"column:updated_at"`
// 	IsActive     bool      `gorm:"column:is_active;default:true;not null"`
// 	IsPremium    bool      `gorm:"column:is_premium;default:false;not null"`
// 	Roles        []Role    `gorm:"many2many:user_roles;foreignKey:ID;joinForeignKey:UserID;References:ID;joinReferences:RoleID"`
// }

type User struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	Email        string    `gorm:"uniqueIndex;not null"`
	PasswordHash string    `gorm:"not null"`
	CreatedAt    time.Time // GORM automatically handles these
	UpdatedAt    time.Time
	IsActive     bool   `gorm:"default:true;not null"`
	IsPremium    bool   `gorm:"default:false;not null"`
	Roles        []Role `gorm:"many2many:user_roles;"`
}
