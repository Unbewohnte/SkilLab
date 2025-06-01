package handler

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/repository"
	"Unbewohnte/SkilLab/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CourseHandler struct {
	courseService *service.CourseService
	userRepo      repository.UserRepository
}

func NewCourseHandler(courseService *service.CourseService, userRepo repository.UserRepository) *CourseHandler {
	return &CourseHandler{courseService: courseService, userRepo: userRepo}
}

func (h *CourseHandler) CreateCourse(c *gin.Context) {
	// Get user from context
	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, domain.ErrorResponse{Message: "Unauthorized"})
		return
	}

	var req service.CreateCourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid request"})
		return
	}

	// Set creator ID from authenticated user
	req.CreatorID = user.(*domain.User).ID

	course, err := h.courseService.CreateCourse(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to create course"})
		return
	}

	c.JSON(http.StatusCreated, course)
}

func (h *CourseHandler) GetCourse(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid course ID"})
		return
	}

	course, err := h.courseService.GetCourse(c.Request.Context(), courseID)
	if err != nil {
		c.JSON(http.StatusNotFound, domain.ErrorResponse{Message: "Course not found"})
		return
	}

	// Get current user
	currentUser, _ := c.Get("user")
	var currentUserID uuid.UUID
	if currentUser != nil {
		currentUserID = currentUser.(*domain.User).ID
	}

	// Check if current user is the creator
	isCreator := currentUser != nil && course.CreatorID == currentUserID

	// Get creator email
	var creatorEmail string
	creator, err := h.userRepo.GetByID(c.Request.Context(), course.CreatorID)
	if err == nil {
		creatorEmail = creator.Email
	}

	// Calculate next part order
	nextPartOrder := 1
	if len(course.Parts) > 0 {
		nextPartOrder = course.Parts[len(course.Parts)-1].Order + 1
	}

	c.HTML(http.StatusOK, "course", gin.H{
		"Course":          course,
		"CreatorEmail":    creatorEmail,
		"IsCreator":       isCreator,
		"NextPartOrder":   nextPartOrder,
		"IsAuthenticated": c.GetBool("isAuthenticated"),
		"User":            currentUser,
	})
}

func (h *CourseHandler) UpdateCourse(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid course ID"})
		return
	}

	// user, exists := c.Get("user")
	// if !exists {
	// 	c.JSON(http.StatusUnauthorized, domain.ErrorResponse{Message: "Unauthorized"})
	// 	return
	// }
	// creatorID := user.(*domain.User).ID

	// // Verify user is course creator
	// isCreator, err := h.courseService.IsCourseCreator(c.Request.Context(), courseID, creatorID)
	// if err != nil {
	// 	c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to verify ownership"})
	// 	return
	// }
	// if !isCreator {
	// 	c.JSON(http.StatusForbidden, domain.ErrorResponse{Message: "Not course owner"})
	// 	return
	// }

	// Use the dedicated update request struct
	var req domain.UpdateCourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid request"})
		return
	}

	// Pass only the updatable fields to the service
	if err := h.courseService.UpdateCourse(c.Request.Context(), courseID, req); err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to update course"})
		return
	}

	// Return the updated course
	updatedCourse, err := h.courseService.GetCourse(c.Request.Context(), courseID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to fetch updated course"})
		return
	}

	c.JSON(http.StatusOK, updatedCourse)
}

func (h *CourseHandler) DeleteCourse(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid course ID"})
		return
	}

	_, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, domain.ErrorResponse{Message: "Unauthorized"})
		return
	}

	// // Verify user is course creator
	// isCreator, err := h.courseService.IsCourseCreator(c.Request.Context(), courseID, user.(*domain.User).ID)
	// if err != nil {
	// 	c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to verify ownership"})
	// 	return
	// }
	// if !isCreator {
	// 	c.JSON(http.StatusForbidden, domain.ErrorResponse{Message: "Not course owner"})
	// 	return
	// }

	if err := h.courseService.DeleteCourse(c.Request.Context(), courseID); err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to delete course"})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *CourseHandler) ListCourses(c *gin.Context) {
	// Public courses
	courses, err := h.courseService.ListPublicCourses(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to list courses"})
		return
	}

	// Add user's private courses if authenticated
	if user, exists := c.Get("user"); exists {
		userCourses, err := h.courseService.ListUserCourses(c.Request.Context(), user.(*domain.User).ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to list user courses"})
			return
		}
		courses = append(courses, userCourses...)
	}

	c.JSON(http.StatusOK, courses)
}
