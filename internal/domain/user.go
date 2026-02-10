package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	Email        string    `gorm:"uniqueIndex;not null"`
	Username     *string   `gorm:"uniqueIndex;size:40"` // Nullable unique field for Unicode usernames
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
	Username   *string     `json:"username"`
	RoleIDs    []uuid.UUID `json:"roles"`
	IsVerified bool        `json:"is_verified"`
}

const (
	MinUsernameLength = 3
	MaxUsernameLength = 40
)

var (
	ErrInvalidUsername  = errors.New("username must be 3-40 characters long and contain only letters, numbers, underscores, hyphens, and Unicode characters")
	ErrUsernameTaken    = errors.New("username is already taken")
	ErrReservedUsername = errors.New("this username is reserved")
)

// PasswordResetToken represents a password reset token
type PasswordResetToken struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index"`
	Token     string    `gorm:"type:text;not null;uniqueIndex"`
	ExpiresAt time.Time `gorm:"type:timestamp;not null;index"`
	Used      bool      `gorm:"type:boolean;default:false"`
	CreatedAt time.Time `gorm:"type:timestamp;default:CURRENT_TIMESTAMP"`
	User      User      `gorm:"foreignKey:UserID"`
}
