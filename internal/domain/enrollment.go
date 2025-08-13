package domain

import (
	"time"

	"github.com/google/uuid"
)

type EnrollmentStatus string

const (
	EnrollmentActive  EnrollmentStatus = "active"
	EnrollmentDropped EnrollmentStatus = "dropped"
)

type Enrollment struct {
	ID         uuid.UUID        `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	UserID     uuid.UUID        `gorm:"type:uuid;not null"`
	CourseID   uuid.UUID        `gorm:"type:uuid;not null"`
	EnrolledAt time.Time        `gorm:"not null"`
	Status     EnrollmentStatus `gorm:"type:varchar(20);not null;default:'active'"`
}

type EnrollmentStats struct {
	TotalEnrollments   int64   `json:"totalEnrollments"`
	ActiveEnrollments  int64   `json:"activeEnrollments"`
	DroppedEnrollments int64   `json:"droppedEnrollments"`
	RecentEnrollments  int64   `json:"recentEnrollments"`
	CompletionRate     float64 `json:"completionRate"` // Percentage of users who completed the course
}

type UserCourseProgress struct {
	CourseID       uuid.UUID `json:"courseId"`
	TotalParts     int       `json:"totalParts"`
	CompletedParts int       `json:"completedParts"`
	Progress       float64   `json:"progress"` // 0-100 percentage
	LastAccessed   time.Time `json:"lastAccessed"`
}
