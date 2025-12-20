package handler

import (
	"net/http"
	"time"

	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AdminHandler struct {
	adminService      *service.AdminService
	userService       *service.UserService
	courseService     *service.CourseService
	roleService       *service.RoleService
	enrollmentService *service.EnrollmentService
}

func NewAdminHandler(
	adminService *service.AdminService,
	userService *service.UserService,
	roleService *service.RoleService,
	courseService *service.CourseService,
	enrollmentService *service.EnrollmentService,
) *AdminHandler {
	return &AdminHandler{
		adminService:      adminService,
		userService:       userService,
		roleService:       roleService,
		courseService:     courseService,
		enrollmentService: enrollmentService,
	}
}

func (h *AdminHandler) UpdateUser(c *gin.Context) {
	var req struct {
		Email      string    `json:"email"`
		IsActive   bool      `json:"is_active"`
		IsPremium  bool      `json:"is_premium"`
		IsVerified bool      `json:"is_verified"`
		Roles      []string  `json:"roles"`
		LastLogin  time.Time `json:"last_login"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}

	// 1. Fetch existing user to preserve fields not in request
	existingUser, err := h.userService.GetByID(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	// 2. Update only the fields provided in request
	existingUser.Email = req.Email
	existingUser.IsActive = req.IsActive
	existingUser.IsPremium = req.IsPremium
	existingUser.IsVerified = req.IsVerified
	existingUser.LastLogin = req.LastLogin

	// 3. Save updated user
	_, err = h.userService.UpdateUser(c.Request.Context(), *existingUser)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update user: " + err.Error()})
		return
	}

	// 4. Convert role IDs to UUIDs
	roleUUIDs := make([]uuid.UUID, 0, len(req.Roles))
	for _, roleID := range req.Roles {
		id, err := uuid.Parse(roleID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid role ID"})
			return
		}
		roleUUIDs = append(roleUUIDs, id)
	}

	// 5. Update user roles
	if err := h.userService.SetUserRoles(c.Request.Context(), userID, roleUUIDs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update user roles: " + err.Error()})
		return
	}

	// 6. Return fully updated user with roles
	updatedUserWithRoles, err := h.userService.GetWithRoles(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load updated user: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"user":    updatedUserWithRoles,
	})
}

func (h *AdminHandler) DeleteUser(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}

	err = h.userService.UserRepo.Delete(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (h *AdminHandler) UpdateCourseBasicInfo(c *gin.Context) {
	var req domain.UpdateCourseBasicInfoRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	courseID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid course ID"})
		return
	}

	err = h.courseService.UpdateCourseBasicInfo(c.Request.Context(), courseID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update course basic information: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Course basic information updated successfully",
	})
}

func (h *AdminHandler) DeleteCourse(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid course ID"})
		return
	}

	// Check if course exists
	_, err = h.courseService.GetCourse(c.Request.Context(), courseID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "course not found"})
		return
	}

	// Delete course (this should handle cascading deletes)
	err = h.courseService.DeleteCourse(c.Request.Context(), courseID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete course"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (h *AdminHandler) GetCourseDetails(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid course ID"})
		return
	}

	course, err := h.courseService.GetCourse(c.Request.Context(), courseID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "course not found"})
		return
	}

	// Get creator name
	creator, err := h.userService.GetByID(c.Request.Context(), course.CreatorID)
	creatorName := "Unknown"
	if err == nil && creator != nil {
		creatorName = creator.Email
	}

	// Get enrollment count
	enrollmentStats, err := h.enrollmentService.GetEnrollmentStats(c.Request.Context(), courseID)
	if err != nil {
		enrollmentStats = &domain.EnrollmentStats{
			TotalEnrollments: 0,
		}
	}

	// Get tags
	tagNames := make([]string, 0, len(course.Tags))
	for _, tag := range course.Tags {
		tagNames = append(tagNames, tag.Name)
	}

	// Get parts count
	partsCount := len(course.Parts)

	c.JSON(http.StatusOK, gin.H{
		"id":          course.ID,
		"title":       course.Title,
		"creatorName": creatorName,
		"summary":     course.Summary,
		"public":      course.Public,
		"createdAt":   course.CreatedAt,
		"tags":        tagNames,
		"enrollments": enrollmentStats.TotalEnrollments,
		"partsCount":  partsCount,
	})
}
