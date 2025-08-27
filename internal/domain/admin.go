package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type AdminStats struct {
	TotalUsers       int64         `json:"totalUsers"`
	TotalCourses     int64         `json:"totalCourses"`
	TotalEnrollments int64         `json:"totalEnrollments"`
	TotalSubmissions int64         `json:"totalSubmissions"`
	NewUsers         int64         `json:"newUsers"`    // Last 7 days
	NewCourses       int64         `json:"newCourses"`  // Last 7 days
	ActiveUsers      int64         `json:"activeUsers"` // Users active in last 30 days
	SystemHealth     SystemHealth  `json:"systemHealth"`
	PopularCourses   []CourseStats `json:"popularCourses"`
	UserGrowth       []GrowthData  `json:"userGrowth"`
	EnrollmentGrowth []GrowthData  `json:"enrollmentGrowth"`
}

type SystemHealth struct {
	Database  bool    `json:"database"`
	Storage   bool    `json:"storage"`
	API       bool    `json:"api"`
	Uptime    float64 `json:"uptime"`    // Percentage
	MemoryUse float64 `json:"memoryUse"` // Percentage
}

type CourseStats struct {
	CourseID    uuid.UUID `json:"courseId"`
	Title       string    `json:"title"`
	Enrollments int64     `json:"enrollments"`
	Completions int64     `json:"completions"`
	Rating      float64   `json:"rating"`
}

type GrowthData struct {
	Date  time.Time `json:"date"`
	Count int64     `json:"count"`
}

// JSONB type for storing JSON data in database
type JSONB map[string]interface{}

// Implement database/serializer interfaces for JSONB
func (j JSONB) Value() (interface{}, error) {
	return json.Marshal(j)
}

func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = JSONB{}
		return nil
	}

	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return nil
	}

	return json.Unmarshal(data, j)
}

type AdminAction struct {
	ID         uuid.UUID `json:"id"`
	UserID     uuid.UUID `json:"userId"`
	Action     string    `json:"action"`
	TargetID   uuid.UUID `json:"targetId"`
	TargetType string    `json:"targetType"`
	Details    JSONB     `json:"details" gorm:"type:jsonb"` // Use JSONB type
	CreatedAt  time.Time `json:"createdAt"`
	User       User      `json:"user" gorm:"foreignKey:UserID"`
}

type AdminLogRequest struct {
	Action     string    `json:"action"`
	TargetID   uuid.UUID `json:"targetId"`
	TargetType string    `json:"targetType"`
	Details    JSONB     `json:"details"`
}
