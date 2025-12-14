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
	LastLogin    time.Time
	IsActive     bool   `gorm:"default:false;not null"`
	IsPremium    bool   `gorm:"default:false;not null"`
	Roles        []Role `gorm:"many2many:user_roles;constraint:OnDelete:CASCADE;"`
	IsVerified   bool   `gorm:"default:false"`
}

type UserStatistics struct {
	CoursesCreated   int64 `json:"coursesCreated"`
	PartsCompleted   int64 `json:"partsCompleted"`
	SubmissionsCount int64 `json:"submissionsCount"`
	EnrollmentsCount int64 `json:"enrollmentsCount"`
}

type UserUpdate struct {
	Email      string      `json:"email"`
	FirstName  string      `json:"first_name"`
	LastName   string      `json:"last_name"`
	RoleIDs    []uuid.UUID `json:"roles"`
	IsVerified bool        `json:"is_verified"`
}
