package domain

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

// JSONB type for storing JSON data in database
type JSONB datatypes.JSON

// Value implements the driver.Valuer interface
func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return []byte(j), nil
}

// Scan implements the sql.Scanner interface
func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = JSONB{}
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return errors.New("failed to scan JSONB value")
	}

	*j = JSONB(bytes)
	return json.Unmarshal(bytes, j)
}

// GormDataType implements gorm's GormDataType interface
func (JSONB) GormDataType() string {
	return "jsonb"
}

// GormDBDataType implements gorm's GormDBDataType interface
func (JSONB) GormDBDataType(db *gorm.DB, field *schema.Field) string {
	switch db.Dialector.Name() {
	case "postgres":
		return "JSONB"
	case "sqlite":
		return "JSON"
	case "sqlserver":
		return "NVARCHAR(MAX)"
	case "mysql":
		return "JSON"
	}
	return ""
}

// PopularCourse represents course statistics for admin dashboard
type PopularCourse struct {
	ID             uuid.UUID
	Title          string
	CreatorName    string
	Enrollments    int64
	CompletionRate float64
}

type AdminStats struct {
	TotalUsers       int
	TotalCourses     int
	TotalEnrollments int
	TotalSubmissions int
	UserGrowth       []GrowthData
	PopularCourses   []PopularCourse
}

type GrowthData struct {
	Date  time.Time
	Count int
}

type AdminAction struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	UserID     uuid.UUID `gorm:"type:uuid"`
	User       User
	Action     string
	TargetID   uuid.UUID `gorm:"type:uuid"`
	TargetType string
	Details    JSONB     `gorm:"type:jsonb"`
	CreatedAt  time.Time `gorm:"autoCreateTime"`
}

type AdminLogRequest struct {
	Action     string
	TargetID   uuid.UUID
	TargetType string
	Details    JSONB
}
