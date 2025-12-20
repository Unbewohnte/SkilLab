package domain

import (
	"time"

	"github.com/google/uuid"
)

type FileVisibility string

const (
	FileVisibilityPublic  FileVisibility = "public"
	FileVisibilityPrivate FileVisibility = "private"
)

type CourseFile struct {
	ID         uuid.UUID      `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	CourseID   uuid.UUID      `gorm:"type:uuid;not null"`
	Name       string         `gorm:"size:255;not null"`
	Data       []byte         `gorm:"type:bytea;not null"` // File content stored directly in DB
	Size       int64          `gorm:"not null"`            // File size in bytes
	MimeType   string         `gorm:"size:100"`            // Store MIME type for proper content handling
	Visibility FileVisibility `gorm:"type:varchar(20);not null;default:'private'"`
	CreatedAt  time.Time      `gorm:"not null"`
}

type Thumbnail struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	CourseID  uuid.UUID `gorm:"type:uuid;not null;unique"` // One thumbnail per course
	Data      []byte    `gorm:"type:bytea;not null"`       // Image data
	MimeType  string    `gorm:"size:100;not null"`         // Image MIME type
	Size      int64     `gorm:"not null"`                  // File size in bytes
	CreatedAt time.Time `gorm:"not null"`
}

type AddFileRequest struct {
	Name       string         `json:"name"`
	Visibility FileVisibility `json:"visibility"`
}

type UpdateFileRequest struct {
	Name       string         `json:"name"`
	Visibility FileVisibility `json:"visibility"`
}

type Course struct {
	ID             uuid.UUID    `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	CreatorID      uuid.UUID    `gorm:"type:uuid;not null"` // Foreign key to User
	Title          string       `gorm:"size:255;not null"`
	Summary        string       `gorm:"type:text;not null"`
	Public         bool         `gorm:"default:false"`
	CreatedAt      time.Time    `gorm:"not null"`
	UpdatedAt      time.Time    `gorm:"not null"`
	Parts          []Part       `gorm:"foreignKey:CourseID;constraint:OnDelete:CASCADE"`
	Tags           []Tag        `gorm:"many2many:course_tags;"`
	CompletedParts int          `gorm:"-" json:"completedParts"`
	TotalParts     int          `gorm:"-" json:"totalParts"`
	Progress       float64      `gorm:"-" json:"progress"`
	Files          []CourseFile `gorm:"foreignKey:CourseID;constraint:OnDelete:CASCADE"`
	Thumbnail      Thumbnail    `gorm:"foreignKey:CourseID;constraint:OnDelete:CASCADE"` // Embedded thumbnail
}

type UpdateCourseRequest struct {
	Title   string    `json:"title"`
	Summary string    `json:"summary"`
	Public  bool      `json:"public"`
	Parts   []PartDTO `json:"parts"`
	Tags    []string  `json:"tags"`
}

type UpdateCourseBasicInfoRequest struct {
	Title   string   `json:"title"`
	Summary string   `json:"summary"`
	Public  bool     `json:"public"`
	Tags    []string `json:"tags,omitempty"` // Optional field
}

type CoursePagination struct {
	Courses    []Course
	Total      int64
	Page       int
	PerPage    int
	TotalPages int
}

type Tag struct {
	ID   uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	Name string    `gorm:"size:100;unique;not null"`
}
