package handler

import (
	"Unbewohnte/SkilLab/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type PageHandler struct {
	courseService service.CourseService
}

func NewPageHandler(courseService service.CourseService) *PageHandler {
	return &PageHandler{
		courseService: courseService,
	}
}

func (h *PageHandler) ServeCoursePage(c *gin.Context) {
	courseID := c.Param("courseId")

	course, err := h.courseService.GetCourse(c.Request.Context(), courseID)
	if err != nil {
		c.HTML(http.StatusNotFound, "404.html", nil)
		return
	}

	c.HTML(http.StatusOK, "course_template.html", gin.H{
		"Course": course,
	})
}

func (h *PageHandler) ServeUserPage(c *gin.Context) {
	userID := c.Param("userId")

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
