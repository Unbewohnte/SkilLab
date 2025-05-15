package middleware

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/pkg/jwt"
	"Unbewohnte/SkilLab/internal/repository"
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	PermissionCourseEdit   = "course.edit"
	PermissionCourseDelete = "course.delete"
	PermissionUserManage   = "user.manage"
	PermissionAll          = "*"
)

func Authorization(requiredPermission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("userID")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		// Get user with roles from database
		userRepo := repository.NewUserRepository(c.MustGet("db").(*gorm.DB))
		user, err := userRepo.GetWithRoles(context.Background(), userID.(uuid.UUID))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Failed to verify permissions"})
			return
		}

		// Check permissions
		if !hasPermission(user, requiredPermission) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
			return
		}

		c.Next()
	}
}

func hasPermission(user *domain.User, required string) bool {
	// Site admin has all permissions
	for _, role := range user.Roles {
		if role.Name == "site_admin" {
			return true
		}
	}

	// Check permissions
	permissions := getFlattenedPermissions(user)
	for _, perm := range permissions {
		if perm == PermissionAll || perm == required {
			return true
		}
	}
	return false
}

func getFlattenedPermissions(user *domain.User) []string {
	var permissions []string
	for _, role := range user.Roles {
		permissions = append(permissions, role.Permissions...)
	}
	return permissions
}

func JWTAuthorization(tokenManager *jwt.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization format"})
			return
		}

		claims, err := tokenManager.ValidateAccessToken(parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			return
		}

		c.Set("userID", claims.UserID)
		c.Set("userEmail", claims.Email)
		c.Next()
	}
}
