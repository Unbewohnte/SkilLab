package handler

import (
	"net/http"

	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/repository"
	"Unbewohnte/SkilLab/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AuthHandler struct {
	userService *service.UserService
	userRepo    repository.UserRepository
}

func NewAuthHandler(userService *service.UserService, userRepo repository.UserRepository) *AuthHandler {
	return &AuthHandler{
		userService: userService,
		userRepo:    userRepo,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req domain.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid request body"})
		return
	}

	user, err := h.userService.Register(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusConflict, domain.ErrorResponse{Message: "Registration failed"})
		return
	}

	h.userService.TokenManager.SetAuthCookies(c, &domain.AuthToken{
		AccessToken:  "temp", // Will be replaced with real tokens
		RefreshToken: "temp",
	})
	c.JSON(http.StatusCreated, user)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req domain.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid credentials"})
		return
	}

	tokens, err := h.userService.Login(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, domain.ErrorResponse{Message: "Invalid credentials"})
		return
	}

	h.userService.TokenManager.SetAuthCookies(c, tokens)
	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	h.userService.TokenManager.ClearAuthCookies(c)
	c.JSON(http.StatusOK, gin.H{"redirect": "/"})
}

func (h *AuthHandler) GetCurrentUser(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
		return
	}

	user, err := h.userService.UserRepo.GetByID(c.Request.Context(), userID.(uuid.UUID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"email": user.Email,
	})
}

func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	currentUser := c.MustGet("user").(*domain.User)

	var updateData struct {
		Email     string `json:"email"`
		IsPremium bool   `json:"isPremium"`
	}

	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid request data"})
		return
	}

	// Update user
	currentUser.Email = updateData.Email
	currentUser.IsPremium = updateData.IsPremium

	if _, err := h.userRepo.Update(c.Request.Context(), *currentUser); err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to update profile"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Profile updated successfully"})
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	currentUser := c.MustGet("user").(*domain.User)

	var passwordData struct {
		CurrentPassword string `json:"currentPassword" binding:"required"`
		NewPassword     string `json:"newPassword" binding:"required,min=8"`
	}

	if err := c.ShouldBindJSON(&passwordData); err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid password data"})
		return
	}

	// Verify current password
	if !h.userService.VerifyPassword(currentUser.PasswordHash, passwordData.CurrentPassword) {
		c.JSON(http.StatusUnauthorized, domain.ErrorResponse{Message: "Current password is incorrect"})
		return
	}

	// Update password
	newHash, err := h.userService.HashPassword(passwordData.NewPassword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to hash new password"})
		return
	}

	// Use the dedicated password update method
	if err := h.userRepo.UpdatePassword(c.Request.Context(), currentUser.ID, newHash); err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to update password"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Password changed successfully"})
}

func (h *AuthHandler) DeleteAccount(c *gin.Context) {
	currentUser := c.MustGet("user").(*domain.User)

	var deleteData struct {
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&deleteData); err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid request data"})
		return
	}

	// Verify password
	if !h.userService.VerifyPassword(currentUser.PasswordHash, deleteData.Password) {
		c.JSON(http.StatusUnauthorized, domain.ErrorResponse{Message: "Password is incorrect"})
		return
	}

	// Delete user
	if err := h.userService.UserRepo.Delete(c.Request.Context(), currentUser.ID); err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to delete account"})
		return
	}

	// Clear authentication cookies
	c.SetCookie("access_token", "", -1, "/", "", false, true)
	c.SetCookie("refresh_token", "", -1, "/", "", false, true)

	c.JSON(http.StatusOK, gin.H{"message": "Account deleted successfully"})
}

func (h *AuthHandler) UpdateEmail(c *gin.Context) {
	currentUser := c.MustGet("user").(*domain.User)

	var updateData struct {
		NewEmail string `json:"newEmail" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid request data"})
		return
	}

	// Verify password
	if !h.userService.VerifyPassword(currentUser.PasswordHash, updateData.Password) {
		c.JSON(http.StatusUnauthorized, domain.ErrorResponse{Message: "Password is incorrect"})
		return
	}

	// Check if email is already in use
	existingUser, err := h.userService.UserRepo.GetByEmail(c.Request.Context(), updateData.NewEmail)
	if err == nil && existingUser.ID != currentUser.ID {
		c.JSON(http.StatusConflict, domain.ErrorResponse{Message: "Email is already in use"})
		return
	}

	// Update email
	if err := h.userService.UserRepo.UpdateEmail(c.Request.Context(), currentUser.ID, updateData.NewEmail); err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to update email"})
		return
	}

	// Update the current user object in context
	currentUser.Email = updateData.NewEmail

	c.JSON(http.StatusOK, gin.H{
		"message":  "Email updated successfully",
		"newEmail": updateData.NewEmail,
	})
}
