package handler

import (
	"net/http"
	"time"

	"Unbewohnte/SkilLab/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AdminHandler struct {
	adminService *service.AdminService
	userService  *service.UserService
	roleService  *service.RoleService
}

func NewAdminHandler(adminService *service.AdminService, userService *service.UserService, roleService *service.RoleService) *AdminHandler {
	return &AdminHandler{
		adminService: adminService,
		userService:  userService,
		roleService:  roleService,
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
