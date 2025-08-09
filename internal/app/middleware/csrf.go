package middleware

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/pkg/jwt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func CSRFMiddleware(tokenManager *jwt.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Allow OPTIONS requests through
		if c.Request.Method == "OPTIONS" {
			c.Next()
			return
		}

		// Skip for safe methods
		if c.Request.Method == http.MethodGet ||
			c.Request.Method == http.MethodHead ||
			c.Request.Method == http.MethodOptions {
			c.Next()
			return
		}

		// Get token from header
		token := c.GetHeader("X-CSRF-Token")
		if token == "" {
			token = c.Query("csrf_token")
		}

		if token == "" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "CSRF token required"})
			return
		}

		// Get user ID (may be uuid.Nil for guests)
		userID := uuid.Nil
		if user, exists := c.Get("user"); exists && user != nil {
			userID = user.(*domain.User).ID
		}

		// Validate token
		if err := tokenManager.ValidateCSRFToken(token, userID); err != nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "invalid CSRF token"})
			return
		}

		c.Next()
	}
}
