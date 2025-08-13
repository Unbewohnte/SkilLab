package handler

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/service"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type EnrollmentHandler struct {
	enrollmentService *service.EnrollmentService
}

func NewEnrollmentHandler(enrollmentService *service.EnrollmentService) *EnrollmentHandler {
	return &EnrollmentHandler{
		enrollmentService: enrollmentService,
	}
}

func (h *EnrollmentHandler) Enroll(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("courseId"))
	if err != nil {
		log.Printf("Enroll: Failed to parse course UUID: %s", err)
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid course ID"})
		return
	}

	user := c.MustGet("user").(*domain.User)

	if err := h.enrollmentService.Enroll(c.Request.Context(), user.ID, courseID); err != nil {
		log.Printf("Enroll: Failed to enroll user: %s", err)
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: err.Error()})
		return
	}

	c.Status(http.StatusCreated)
}

func (h *EnrollmentHandler) Unenroll(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("courseId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid course ID"})
		return
	}

	user := c.MustGet("user").(*domain.User)

	if err := h.enrollmentService.Unenroll(c.Request.Context(), user.ID, courseID); err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *EnrollmentHandler) CheckEnrollment(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("courseId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid course ID"})
		return
	}

	user := c.MustGet("user").(*domain.User)

	isEnrolled, err := h.enrollmentService.IsEnrolled(c.Request.Context(), user.ID, courseID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to check enrollment"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"isEnrolled": isEnrolled})
}

func (h *EnrollmentHandler) GetEnrollmentCount(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("courseId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid course ID"})
		return
	}

	count, err := h.enrollmentService.CountEnrollments(c.Request.Context(), courseID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to get enrollment count"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"count": count})
}

func (h *EnrollmentHandler) GetEnrolledUsers(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("courseId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid course ID"})
		return
	}

	users, err := h.enrollmentService.GetEnrolledUsers(c.Request.Context(), courseID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to get enrolled users"})
		return
	}

	c.JSON(http.StatusOK, users)
}

func (h *EnrollmentHandler) GetEnrollmentStats(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("courseId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid course ID"})
		return
	}

	stats, err := h.enrollmentService.GetEnrollmentStats(c.Request.Context(), courseID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to get enrollment stats"})
		return
	}

	c.JSON(http.StatusOK, stats)
}
