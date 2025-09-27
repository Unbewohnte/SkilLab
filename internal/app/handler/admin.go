package handler

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	adminService *service.AdminService
}

func NewAdminHandler(adminService *service.AdminService) *AdminHandler {
	return &AdminHandler{
		adminService: adminService,
	}
}

func (h *AdminHandler) GetStats(c *gin.Context) {
	stats, err := h.adminService.GetStats(c.Request.Context())
	if err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_admin", "failed_to_get_statistics")
		return
	}

	c.JSON(http.StatusOK, stats)
}

func (h *AdminHandler) GetRecentActivities(c *gin.Context) {
	limit := 10
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	activities, err := h.adminService.GetRecentActivities(c.Request.Context(), limit)
	if err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_admin", "failed_to_get_activities")
		return
	}

	c.JSON(http.StatusOK, activities)
}

func (h *AdminHandler) LogAction(c *gin.Context) {
	user := c.MustGet("user").(*domain.User)

	var req domain.AdminLogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_admin", "invalid_request")
		return
	}

	if err := h.adminService.LogAction(c.Request.Context(), user.ID, req); err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_admin", "failed_to_log")
		return
	}

	c.Status(http.StatusCreated)
}
