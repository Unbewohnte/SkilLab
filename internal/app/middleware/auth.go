package middleware

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/pkg/jwt"
	"Unbewohnte/SkilLab/internal/repository"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AuthMiddleware struct {
	userRepo repository.UserRepository
	tm       *jwt.TokenManager
}

func NewAuthMiddleware(db *gorm.DB, tm *jwt.TokenManager) *AuthMiddleware {
	return &AuthMiddleware{
		userRepo: repository.NewUserRepository(db),
		tm:       tm,
	}
}

func hasPermission(user *domain.User, required string) bool {
	// Check permissions
	permissions := getFlattenedPermissions(user)
	for _, perm := range permissions {
		if perm == "*" || perm == required {
			return true
		}
	}
	return false
}

func (m *AuthMiddleware) Authorization(requiredPermission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("userID")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		user, err := m.userRepo.GetWithRoles(c.Request.Context(), userID.(uuid.UUID))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Failed to verify permissions"})
			return
		}

		if !hasPermission(user, requiredPermission) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
			return
		}

		c.Next()
	}
}

func (m *AuthMiddleware) RequiresPerm(permission string) gin.HandlerFunc {
	return m.Authorization(permission)
}

func (m *AuthMiddleware) RequiresView() gin.HandlerFunc {
	return m.RequiresPerm("site.view")
}

func (m *AuthMiddleware) RequiresCourseCreation() gin.HandlerFunc {
	return m.RequiresPerm("course.create")
}

func getFlattenedPermissions(user *domain.User) []string {
	var permissions []string
	for _, role := range user.Roles {
		permissions = append(permissions, role.Permissions...)
	}
	return permissions
}

func (m *AuthMiddleware) JWTAuthorization(tm *jwt.TokenManager) gin.HandlerFunc {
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
