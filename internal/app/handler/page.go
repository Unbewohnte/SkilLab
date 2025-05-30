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

func (h *PageHandler) ServeCoursePage(c *gin.Context) {
	courseID, err := uuid.FromBytes([]byte(c.Param("courseId")))
	if err != nil {
		c.HTML(http.StatusBadRequest, "404.html", nil)
		return
	}

	course, err := h.courseService.GetCourse(c.Request.Context(), courseID)
	if err != nil {
		c.HTML(http.StatusNotFound, "404.html", nil)
		return
	}

	c.HTML(http.StatusOK, "course.html", gin.H{
		"Course": course,
	})
}

func (h *PageHandler) ServeUserPage(c *gin.Context) {
	userID, err := uuid.FromBytes([]byte(c.Param("userId")))
	if err != nil {
		c.HTML(http.StatusBadRequest, "404.html", nil)
		return
	}

	course, err := h.courseService.GetCourse(c.Request.Context(), userID)
	if err != nil {
		c.HTML(http.StatusNotFound, "404.html", nil)
		return
	}

	c.HTML(http.StatusOK, "course_template.html", gin.H{
		"Course": course,
	})
}

func (h *PageHandler) ServeDynamicPage(c *gin.Context) {
	c.HTML(http.StatusOK, c.Param("pageName")+".html", nil)
}

func (h *PageHandler) Index(c *gin.Context) {
	isAuthenticated := c.GetBool("isAuthenticated")
	email := c.GetString("userEmail")

	// Fetch public courses
	courses, err := h.courseService.ListPublicCourses(c.Request.Context())
	if err != nil {
		// Handle error, but still show the page
		courses = []domain.Course{}
	}

	c.HTML(200, "index", gin.H{
		"Title":           "SkilLab",
		"IsAuthenticated": isAuthenticated,
		"UserEmail":       email,
		"Courses":         courses,
	})
}

func (h *PageHandler) Login(c *gin.Context) {
	c.HTML(200, "login", gin.H{
		"Title":           "Login form",
		"IsAuthenticated": c.MustGet("isAuthenticated").(bool),
		"UserEmail":       c.MustGet("userEmail").(string),
	})
}

func (h *PageHandler) NotFound(c *gin.Context) {
	c.HTML(200, "404", gin.H{
		"Title":           "Not Found!",
		"IsAuthenticated": c.MustGet("isAuthenticated").(bool),
		"UserEmail":       c.MustGet("userEmail").(string),
	})
}

func (h *PageHandler) UserProfile(c *gin.Context) {
	c.HTML(200, "profile", gin.H{
		"Title":           "Profile",
		"IsAuthenticated": c.MustGet("isAuthenticated").(bool),
		"UserEmail":       c.MustGet("userEmail").(string),
	})
}

func (h *PageHandler) Registration(c *gin.Context) {
	c.HTML(200, "registration", gin.H{
		"Title":           "Registration form",
		"IsAuthenticated": c.MustGet("isAuthenticated").(bool),
		"UserEmail":       c.MustGet("userEmail").(string),
	})
}

func (h *PageHandler) About(c *gin.Context) {
	c.HTML(200, "about", gin.H{
		"Title":           "About",
		"IsAuthenticated": c.MustGet("isAuthenticated").(bool),
		"UserEmail":       c.MustGet("userEmail").(string),
	})
}

func (h *PageHandler) CourseCreation(c *gin.Context) {
	c.HTML(200, "courseCreation", gin.H{
		"Title":           "Course Creation Form",
		"IsAuthenticated": c.MustGet("isAuthenticated").(bool),
		"UserEmail":       c.MustGet("userEmail").(string),
	})
}
