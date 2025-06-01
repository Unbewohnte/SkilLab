package handler

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/repository"
	"Unbewohnte/SkilLab/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PageHandler struct {
	courseService *service.CourseService
	userRepo      repository.UserRepository
}

func NewPageHandler(courseService *service.CourseService, userRepo repository.UserRepository) *PageHandler {
	return &PageHandler{
		courseService: courseService,
		userRepo:      userRepo,
	}
}

func (h *PageHandler) Index(c *gin.Context) {
	isAuthenticated := c.GetBool("isAuthenticated")
	user, _ := c.Get("user")

	// Fetch public courses
	courses, err := h.courseService.ListPublicCourses(c.Request.Context())
	if err != nil {
		// Handle error, but still show the page
		courses = []domain.Course{}
	}

	c.HTML(200, "index", gin.H{
		"Title":           "SkilLab",
		"IsAuthenticated": isAuthenticated,
		"User":            user,
		"Courses":         courses,
	})
}

func (h *PageHandler) Course(c *gin.Context) {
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

func (h *PageHandler) Login(c *gin.Context) {
	c.HTML(200, "login", gin.H{
		"Title":           "Login form",
		"IsAuthenticated": c.MustGet("isAuthenticated").(bool),
		"User":            c.MustGet("user"),
	})
}

func (h *PageHandler) Error(c *gin.Context, err domain.ErrorResponse) {
	c.HTML(err.Code, "error", gin.H{
		"Title":           err.Code,
		"IsAuthenticated": c.MustGet("isAuthenticated").(bool),
		"User":            c.MustGet("user"),
		"Error":           err,
	})
}

func (h *PageHandler) NotFound(c *gin.Context) {
	h.Error(c, domain.NewErrorResponse(http.StatusNotFound, "Not found!"))
}

func (h *PageHandler) Forbidden(c *gin.Context) {
	h.Error(c, domain.NewErrorResponse(http.StatusForbidden, "Forbidden!"))
}

func (h *PageHandler) BadRequest(c *gin.Context) {
	h.Error(c, domain.NewErrorResponse(http.StatusBadRequest, "Bad request!"))
}

func (h *PageHandler) UserProfile(c *gin.Context) {
	c.HTML(200, "profile", gin.H{
		"Title":           "Profile",
		"IsAuthenticated": c.MustGet("isAuthenticated").(bool),
		"User":            c.MustGet("user"),
	})
}

func (h *PageHandler) Registration(c *gin.Context) {
	c.HTML(200, "registration", gin.H{
		"Title":           "Registration form",
		"IsAuthenticated": c.MustGet("isAuthenticated").(bool),
		"User":            c.MustGet("user"),
	})
}

func (h *PageHandler) About(c *gin.Context) {
	c.HTML(200, "about", gin.H{
		"Title":           "About",
		"IsAuthenticated": c.MustGet("isAuthenticated").(bool),
		"User":            c.MustGet("user"),
	})
}

func (h *PageHandler) CourseCreation(c *gin.Context) {
	c.HTML(200, "courseCreation", gin.H{
		"Title":           "Course Creation Form",
		"IsAuthenticated": c.MustGet("isAuthenticated").(bool),
		"User":            c.MustGet("user"),
	})
}

func (h *PageHandler) CourseEdit(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.BadRequest(c)
		return
	}

	// Get course with parts
	course, err := h.courseService.GetCourse(c.Request.Context(), courseID)
	if err != nil {
		h.NotFound(c)
		return
	}

	c.HTML(200, "courseEdit", gin.H{
		"Title":           "Edit Course: " + course.Title,
		"IsAuthenticated": c.MustGet("isAuthenticated").(bool),
		"User":            c.MustGet("user"),
		"Course":          course,
	})
}
