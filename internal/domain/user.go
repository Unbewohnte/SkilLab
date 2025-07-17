package domain

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	Email        string    `gorm:"uniqueIndex;not null"`
	PasswordHash string    `gorm:"not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	IsActive     bool   `gorm:"default:true;not null"`
	IsPremium    bool   `gorm:"default:false;not null"`
	Roles        []Role `gorm:"many2many:user_roles;constraint:OnDelete:CASCADE;"`
}

type UserDTO struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	IsActive  bool
}

// Converts domain.User to safe Data Transfer Object
func (u *User) ToDTO() *UserDTO {
	return &UserDTO{
		ID:        u.ID,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
		IsActive:  u.IsActive,
	}
}

type UserStatistics struct {
	CoursesCreated   int64 `json:"coursesCreated"`
	PartsCompleted   int64 `json:"partsCompleted"`
	SubmissionsCount int64 `json:"submissionsCount"`
}
