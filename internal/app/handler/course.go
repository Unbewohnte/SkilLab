package handler

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// type CourseHandler struct {
// 	courseService service.CourseService
// }

// func NewCourseHandler(courseService service.CourseService) *CourseHandler {
// 	return &CourseHandler{
// 		courseService: courseService,
// 	}
// }

// // CreateCourse creates a new course
// func (h *CourseHandler) CreateCourse(c *gin.Context) {
// 	var course domain.Course
// 	if err := c.ShouldBindJSON(&course); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
// 		return
// 	}

// 	userID := c.MustGet("userID").(uuid.UUID)
// 	course.CreatorID = userID

// 	createdCourse, err := h.courseService.CreateCourse(c.Request.Context(), course)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}

// 	if err := h.courseService.AssignCreatorRole(c.Request.Context(), userID); err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"warning": "Course created but failed to assign creator role",
// 			"course":  createdCourse,
// 		})
// 		return
// 	}

// 	c.JSON(http.StatusCreated, createdCourse)
// }

// // UpdateCourse updates an existing course
// func (h *CourseHandler) UpdateCourse(c *gin.Context) {
// 	courseID, err := uuid.Parse(c.Param("id"))
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid course ID"})
// 		return
// 	}

// 	var updateData struct {
// 		Title       string `json:"title"`
// 		Description string `json:"description"`
// 	}
// 	if err := c.ShouldBindJSON(&updateData); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
// 		return
// 	}

// 	// Get current user from context
// 	currentUserID := c.MustGet("userID").(uuid.UUID)

// 	// Verify user is the course creator
// 	course, err := h.courseService.GetCourse(c.Request.Context(), courseID)
// 	if err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Course not found"})
// 		return
// 	}

// 	if course.CreatorID != currentUserID {
// 		c.JSON(http.StatusForbidden, gin.H{"error": "You are not the creator of this course"})
// 		return
// 	}

// 	updatedCourse, err := h.courseService.UpdateCourse(c.Request.Context(), courseID, domain.Course{
// 		Title:       updateData.Title,
// 		Description: updateData.Description,
// 	})
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, updatedCourse)
// }

// // GetCourse retrieves a course by ID
// func (h *CourseHandler) GetCourse(c *gin.Context) {
// 	courseID, err := uuid.Parse(c.Param("id"))
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid course ID"})
// 		return
// 	}

// 	course, err := h.courseService.GetCourse(c.Request.Context(), courseID)
// 	if err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Course not found"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, course)
// }

type CourseHandler struct {
	courseService *service.CourseService
}

func NewCourseHandler(courseService *service.CourseService) *CourseHandler {
	return &CourseHandler{courseService: courseService}
}

func (h *CourseHandler) CreateCourse(c *gin.Context) {
	var req service.CreateCourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid request"})
		return
	}

	// Get user ID from context (set by auth middleware)
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, domain.ErrorResponse{Message: "Unauthorized"})
		return
	}
	req.CreatorID = userID.(uuid.UUID)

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

	// Check if user can access private course
	userID, exists := c.Get("userID")
	if !course.Public && (!exists || (exists && course.CreatorID != userID.(uuid.UUID))) {
		c.JSON(http.StatusForbidden, domain.ErrorResponse{Message: "Access denied"})
		return
	}

	c.JSON(http.StatusOK, course)
}

func (h *CourseHandler) UpdateCourse(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid course ID"})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, domain.ErrorResponse{Message: "Unauthorized"})
		return
	}

	// Verify user is course creator
	isCreator, err := h.courseService.IsCourseCreator(c.Request.Context(), courseID, userID.(uuid.UUID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to verify ownership"})
		return
	}
	if !isCreator {
		c.JSON(http.StatusForbidden, domain.ErrorResponse{Message: "Not course owner"})
		return
	}

	var course domain.Course
	if err := c.ShouldBindJSON(&course); err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid request"})
		return
	}

	// Ensure ID matches
	course.ID = courseID

	if err := h.courseService.UpdateCourse(c.Request.Context(), &course); err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to update course"})
		return
	}

	c.JSON(http.StatusOK, course)
}

func (h *CourseHandler) DeleteCourse(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid course ID"})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, domain.ErrorResponse{Message: "Unauthorized"})
		return
	}

	// Verify user is course creator
	isCreator, err := h.courseService.IsCourseCreator(c.Request.Context(), courseID, userID.(uuid.UUID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to verify ownership"})
		return
	}
	if !isCreator {
		c.JSON(http.StatusForbidden, domain.ErrorResponse{Message: "Not course owner"})
		return
	}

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
	if userID, exists := c.Get("userID"); exists {
		userCourses, err := h.courseService.ListUserCourses(c.Request.Context(), userID.(uuid.UUID))
		if err != nil {
			c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to list user courses"})
			return
		}
		courses = append(courses, userCourses...)
	}

	c.JSON(http.StatusOK, courses)
}
