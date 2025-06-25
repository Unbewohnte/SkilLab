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
	partService   *service.PartService
	userRepo      repository.UserRepository
}

func NewCourseHandler(courseService *service.CourseService, userRepo repository.UserRepository, partService *service.PartService) *CourseHandler {
	return &CourseHandler{courseService: courseService, userRepo: userRepo, partService: partService}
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

func (h *CourseHandler) UpdateCourse(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("courseId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid course ID"})
		return
	}

	var req domain.UpdateCourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid request"})
		return
	}

	if err := h.courseService.UpdateCourse(c.Request.Context(), courseID, req); err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to update course"})
		return
	}

	// Return minimal success response
	c.JSON(http.StatusOK, gin.H{"status": "success"})
}

func (h *CourseHandler) DeleteCourse(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("courseId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid course ID"})
		return
	}

	_, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, domain.ErrorResponse{Message: "Unauthorized"})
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

func (h *CourseHandler) SubmitSolution(c *gin.Context) {
	partID, err := uuid.Parse(c.Param("partId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid part ID"})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, domain.ErrorResponse{Message: "Unauthorized"})
		return
	}

	var req struct {
		Code string `json:"code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid request"})
		return
	}

	result, err := h.partService.SubmitSolution(c.Request.Context(), userID.(uuid.UUID), partID, req.Code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to grade solution"})
		return
	}

	c.JSON(http.StatusOK, result)
}

type PartUpdateRequest struct {
	Title     string            `json:"title"`
	Content   string            `json:"content"`
	Order     int               `json:"order"`
	TestCases []domain.TestCase `json:"testCases"`
}

func (h *CourseHandler) UpdatePart(c *gin.Context) {
	partID, err := uuid.Parse(c.Param("partId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid part ID"})
		return
	}

	var req PartUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	// Convert to domain test cases
	var testCases []domain.TestCase
	for _, tc := range req.TestCases {
		testCases = append(testCases, domain.TestCase{
			ID:             tc.ID,
			Input:          tc.Input,
			ExpectedOutput: tc.ExpectedOutput,
			Visible:        tc.Visible,
		})
	}

	// Update part
	if err := h.partService.UpdatePart(
		c.Request.Context(),
		partID,
		req.Title,
		req.Content,
		req.Order,
		testCases,
	); err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to update part: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success"})
}

func (h *CourseHandler) DeletePart(c *gin.Context) {
	partID, err := uuid.Parse(c.Param("partId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid part ID"})
		return
	}

	if err := h.partService.DeletePart(c.Request.Context(), partID); err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to delete part"})
		return
	}

	c.Status(http.StatusNoContent)
}
