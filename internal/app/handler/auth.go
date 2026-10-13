package handler

import (
	"errors"
	"net/http"
	"net/url"

	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/pkg/email"
	"Unbewohnte/SkilLab/internal/repository"
	"Unbewohnte/SkilLab/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AuthHandler struct {
	userService *service.UserService
	userRepo    repository.UserRepository
	fromAddress string
}

func NewAuthHandler(userService *service.UserService, userRepo repository.UserRepository, fromAddress string) *AuthHandler {
	return &AuthHandler{
		userService: userService,
		userRepo:    userRepo,
		fromAddress: fromAddress,
	}
}

func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_auth", "verification_token_required")
		return
	}

	err := h.userService.VerifyEmail(c.Request.Context(), token)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidVerificationToken) {
			ErrorResponseTranslated(c, http.StatusBadRequest, "backend_auth", "invalid_verification_token")
		} else if errors.Is(err, domain.ErrVerificationTokenExpired) {
			ErrorResponseTranslated(c, http.StatusBadRequest, "backend_auth", "verification_token_expired")
		} else {
			ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_auth", "failed_to_verify_email")
		}
		return
	}

	c.Redirect(http.StatusTemporaryRedirect, "/login")
}

func (h *AuthHandler) ResendVerificationEmail(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_auth", "invalid_request")
		return
	}

	err := h.userService.ResendVerificationEmail(c.Request.Context(), req.Email)
	if err != nil {
		if errors.Is(err, domain.ErrUserAlreadyVerified) {
			ErrorResponseTranslated(c, http.StatusBadRequest, "backend_auth", "user_already_verified")
		} else {
			ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_auth", "failed_to_resend_verification_email")
		}
		return
	}

	SuccessResponseTranslated(c, gin.H{}, "backend_auth", "verification_email_sent")
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req domain.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_auth", "invalid_request_body")
		return
	}

	// Check if user already exists
	existingUser, err := h.userRepo.GetByEmail(c.Request.Context(), req.Email)
	if err == nil && existingUser != nil {
		ErrorResponseTranslated(c, http.StatusConflict, "backend_auth", "email_already_exists")
		return
	}

	user, err := h.userService.Register(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, domain.ErrUserAlreadyExists) {
			ErrorResponseTranslated(c, http.StatusConflict, "backend_auth", "user_already_exists")
		} else if errors.Is(err, domain.ErrUsernameTaken) {
			ErrorResponseTranslated(c, http.StatusConflict, "backend_auth", "username_already_taken")
		} else if errors.Is(err, domain.ErrInvalidUsername) {
			ErrorResponseTranslated(c, http.StatusBadRequest, "backend_auth", "invalid_username_format")
		} else {
			ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_auth", "registration_failed")
		}
		return
	}

	response := gin.H{"user_id": user.ID}
	if user.Username != nil {
		response["username"] = *user.Username
	}

	SuccessResponseTranslated(c, response, "backend_auth", "registration_successful")
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req domain.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_auth", "invalid_credentials")
		return
	}

	tokens, err := h.userService.Login(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotVerified) {
			ErrorResponseTranslated(c, http.StatusForbidden, "backend_auth", "email_not_verified")
		} else {
			ErrorResponseTranslated(c, http.StatusUnauthorized, "backend_auth", "invalid_credentials")
		}
		return
	}

	h.userService.TokenManager.SetAuthCookies(c, tokens)
	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	h.userService.TokenManager.ClearAuthCookies(c)
	SuccessResponseTranslated(c, gin.H{"redirect": "/"}, "backend_auth", "logged_out")
}

func (h *AuthHandler) GetCurrentUser(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		ErrorResponseTranslated(c, http.StatusUnauthorized, "backend_auth", "not_authenticated")
		return
	}

	user, err := h.userService.UserRepo.GetByID(c.Request.Context(), userID.(uuid.UUID))
	if err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_auth", "failed_to_fetch_user")
		return
	}

	response := gin.H{
		"email": user.Email,
	}

	if user.Username != nil {
		response["username"] = *user.Username
	}

	c.JSON(http.StatusOK, response)
}

func (h *AuthHandler) UpdateUsername(c *gin.Context) {
	currentUser := c.MustGet("user").(*domain.User)

	var updateData struct {
		Username string `json:"username" binding:"required"`
	}

	if err := c.ShouldBindJSON(&updateData); err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_auth", "invalid_request_data")
		return
	}

	// Validate username format
	if err := h.userService.ValidateUsername(updateData.Username); err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_auth", "invalid_username_format")
		return
	}

	// Check if username is available
	available, err := h.userService.IsUsernameAvailable(c.Request.Context(), updateData.Username)
	if err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_auth", "username_check_failed")
		return
	}
	if !available {
		ErrorResponseTranslated(c, http.StatusConflict, "backend_auth", "username_already_taken")
		return
	}

	// Update username
	if err := h.userService.SetUsername(c.Request.Context(), currentUser.ID, updateData.Username); err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_auth", "failed_to_update_username")
		return
	}

	SuccessResponseTranslated(c, gin.H{"username": updateData.Username}, "backend_auth", "username_updated")
}

func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	currentUser := c.MustGet("user").(*domain.User)

	var updateData struct {
		Email     string  `json:"email"`
		Username  *string `json:"username"`
		IsPremium bool    `json:"isPremium"`
	}

	if err := c.ShouldBindJSON(&updateData); err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_auth", "invalid_request_data")
		return
	}

	// Handle username update if provided and changed
	if updateData.Username != nil && (currentUser.Username == nil || *updateData.Username != *currentUser.Username) {
		// Validate username format
		if err := h.userService.ValidateUsername(*updateData.Username); err != nil {
			ErrorResponseTranslated(c, http.StatusBadRequest, "backend_auth", "invalid_username_format")
			return
		}

		// Check availability
		available, err := h.userService.IsUsernameAvailable(c.Request.Context(), *updateData.Username)
		if err != nil {
			ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_auth", "username_check_failed")
			return
		}
		if !available {
			ErrorResponseTranslated(c, http.StatusConflict, "backend_auth", "username_already_taken")
			return
		}

		// Update username
		currentUser.Username = updateData.Username
	}

	// Update user
	currentUser.Email = updateData.Email
	currentUser.IsPremium = updateData.IsPremium

	if _, err := h.userRepo.Update(c.Request.Context(), *currentUser); err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_auth", "failed_to_update_profile")
		return
	}

	SuccessResponseTranslated(c, gin.H{}, "backend_auth", "profile_updated")
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	currentUser := c.MustGet("user").(*domain.User)

	var passwordData struct {
		CurrentPassword string `json:"currentPassword" binding:"required"`
		NewPassword     string `json:"newPassword" binding:"required,min=8"`
	}

	if err := c.ShouldBindJSON(&passwordData); err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_auth", "invalid_password_data")
		return
	}

	// Verify current password
	if !h.userService.VerifyPassword(currentUser.PasswordHash, passwordData.CurrentPassword) {
		ErrorResponseTranslated(c, http.StatusUnauthorized, "backend_auth", "current_password_incorrect")
		return
	}

	// Update password
	newHash, err := h.userService.HashPassword(passwordData.NewPassword)
	if err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_auth", "failed_to_hash_password")
		return
	}

	if err := h.userRepo.UpdatePassword(c.Request.Context(), currentUser.ID, newHash); err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_auth", "failed_to_update_password")
		return
	}

	SuccessResponseTranslated(c, gin.H{}, "backend_auth", "password_changed")
}

func (h *AuthHandler) DeleteAccount(c *gin.Context) {
	currentUser := c.MustGet("user").(*domain.User)

	var deleteData struct {
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&deleteData); err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_auth", "invalid_request_data")
		return
	}

	if !h.userService.VerifyPassword(currentUser.PasswordHash, deleteData.Password) {
		ErrorResponseTranslated(c, http.StatusUnauthorized, "backend_auth", "password_incorrect")
		return
	}

	if err := h.userService.UserRepo.Delete(c.Request.Context(), currentUser.ID); err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_auth", "failed_to_delete_account")
		return
	}

	// Clear cookies manually (since SuccessResponseTranslated sets JSON, but we need custom cookies)
	c.SetCookie("access_token", "", -1, "/", "", false, true)
	c.SetCookie("refresh_token", "", -1, "/", "", false, true)

	SuccessResponseTranslated(c, gin.H{}, "backend_auth", "account_deleted")
}

func (h *AuthHandler) UpdateEmail(c *gin.Context) {
	currentUser := c.MustGet("user").(*domain.User)

	var updateData struct {
		NewEmail string `json:"newEmail" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&updateData); err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_auth", "invalid_request_data")
		return
	}

	if !h.userService.VerifyPassword(currentUser.PasswordHash, updateData.Password) {
		ErrorResponseTranslated(c, http.StatusUnauthorized, "backend_auth", "password_incorrect")
		return
	}

	existingUser, err := h.userService.UserRepo.GetByEmail(c.Request.Context(), updateData.NewEmail)
	if err == nil && existingUser != nil && existingUser.ID != currentUser.ID {
		ErrorResponseTranslated(c, http.StatusConflict, "backend_auth", "email_already_in_use")
		return
	}

	if err := h.userService.UserRepo.UpdateEmail(c.Request.Context(), currentUser.ID, updateData.NewEmail); err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_auth", "failed_to_update_email")
		return
	}

	currentUser.Email = updateData.NewEmail

	SuccessResponseTranslated(c, gin.H{"newEmail": updateData.NewEmail}, "backend_auth", "email_updated")
}

// TestEmail sends a probe message to the configured from address so an
// administrator can verify SMTP settings without exposing a fixed recipient.
func (h *AuthHandler) TestEmail(c *gin.Context) {
	if h.fromAddress == "" {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_auth", "email_test_failed")
		return
	}

	testEmail := email.Email{
		To:      h.fromAddress,
		Subject: "Test Email from SkilLab",
		Body:    "This is a test email to verify SMTP configuration is working.",
	}

	err := h.userService.EmailService.Send(testEmail)
	if err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_auth", "email_test_failed")
		return
	}

	SuccessResponseTranslated(c, gin.H{}, "backend_auth", "test_email_sent")
}

func (h *AuthHandler) CheckUsernameAvailability(c *gin.Context) {
	username := c.Param("username")
	if username == "" {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_auth", "username_required")
		return
	}

	// Decode URL-encoded username (spaces will be encoded as %20 or +)
	decodedUsername, err := url.QueryUnescape(username)
	if err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_auth", "invalid_username_format")
		return
	}

	available, err := h.userService.IsUsernameAvailable(c.Request.Context(), decodedUsername)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidUsername) {
			ErrorResponseTranslated(c, http.StatusBadRequest, "backend_auth", "invalid_username_format")
		} else {
			ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_auth", "username_check_failed")
		}
		return
	}

	if available {
		c.Status(http.StatusNoContent) // 204 No Content = available
	} else {
		c.Status(http.StatusConflict) // 409 Conflict = taken
	}
}

// RequestPasswordReset handles POST /api/v1/forgot-password
func (h *AuthHandler) RequestPasswordReset(c *gin.Context) {
	var req domain.PasswordResetRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_auth", "invalid_request")
		return
	}

	err := h.userService.RequestPasswordReset(c.Request.Context(), req.Email)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotVerified) {
			ErrorResponseTranslated(c, http.StatusBadRequest, "backend_auth", "email_not_verified")
			return
		}
		// For security, don't reveal if email exists or not
		// Always return success even if user doesn't exist
	}

	// Always return success for security (prevent email enumeration)
	SuccessResponseTranslated(c, gin.H{}, "backend_auth", "password_reset_email_sent")
}

// ResetPassword handles POST /api/v1/reset-password
func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var req domain.PasswordResetConfirm

	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_auth", "invalid_request")
		return
	}

	err := h.userService.ResetPassword(c.Request.Context(), req.Token, req.Password)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidResetToken) {
			ErrorResponseTranslated(c, http.StatusBadRequest, "backend_auth", "invalid_reset_token")
		} else if errors.Is(err, domain.ErrResetTokenExpired) {
			ErrorResponseTranslated(c, http.StatusBadRequest, "backend_auth", "reset_token_expired")
		} else {
			ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_auth", "password_reset_failed")
		}
		return
	}

	SuccessResponseTranslated(c, gin.H{}, "backend_auth", "password_reset_successful")
}
