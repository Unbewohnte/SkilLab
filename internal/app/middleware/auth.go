package middleware

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/pkg/jwt"
	"Unbewohnte/SkilLab/internal/repository"
	"context"
	"net/http"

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

func JWTAuthorization(tm *jwt.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		accessToken, err := c.Cookie("access_token")
		if err != nil {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		claims, err := tm.ValidateAccessToken(accessToken)
		if err != nil {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		c.Set("userID", claims.UserID)
		c.Set("email", claims.Email)
		c.Next()
	}
}
