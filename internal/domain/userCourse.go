package domain

import (
	"time"

	"github.com/google/uuid"
)

type UserCourse struct {
	UserID     uuid.UUID `gorm:"type:uuid;primaryKey"`
	CourseID   uuid.UUID `gorm:"type:uuid;primaryKey"`
	EnrolledAt time.Time
}
