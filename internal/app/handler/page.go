package handler

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PageHandler struct {
	courseService *service.CourseService
}

func NewPageHandler(courseService *service.CourseService) *PageHandler {
	return &PageHandler{
		courseService: courseService,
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

func (h *PageHandler) Login(c *gin.Context) {
	c.HTML(200, "login", gin.H{
		"Title":           "Login form",
		"IsAuthenticated": c.MustGet("isAuthenticated").(bool),
		"User":            c.MustGet("user"),
	})
}

func (h *PageHandler) NotFound(c *gin.Context) {
	c.HTML(200, "404", gin.H{
		"Title":           "Not Found!",
		"IsAuthenticated": c.MustGet("isAuthenticated").(bool),
		"User":            c.MustGet("user"),
	})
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
		c.HTML(http.StatusBadRequest, "404", nil)
		return
	}

	// Get course with parts
	course, err := h.courseService.GetCourse(c.Request.Context(), courseID)
	if err != nil {
		c.HTML(http.StatusNotFound, "404", nil)
		return
	}

	user, exists := c.Get("user")
	if !exists {
		c.HTML(http.StatusForbidden, "403", nil)
		return
	}

	isCreator, err := h.courseService.IsCourseCreator(c.Request.Context(), courseID, user.(*domain.User).ID)
	if err != nil || !isCreator {
		c.HTML(http.StatusForbidden, "403", nil)
		return
	}

	c.HTML(200, "courseEdit", gin.H{
		"Title":           "Edit Course: " + course.Title,
		"IsAuthenticated": c.MustGet("isAuthenticated").(bool),
		"User":            c.MustGet("user"),
		"Course":          course,
	})
}
