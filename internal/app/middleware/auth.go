package middleware

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/pkg/jwt"
	"Unbewohnte/SkilLab/internal/repository"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AuthMiddleware struct {
	db       *gorm.DB
	tm       *jwt.TokenManager
	userRepo repository.UserRepository
}

func NewAuthMiddleware(db *gorm.DB, tm *jwt.TokenManager) *AuthMiddleware {
	return &AuthMiddleware{
		db:       db,
		tm:       tm,
		userRepo: repository.NewUserRepository(db),
	}
}

func (m *AuthMiddleware) JWTAuthorization() gin.HandlerFunc {
	return func(c *gin.Context) {
		accessToken, err := c.Cookie("access_token")
		if err != nil {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		claims, err := m.tm.ValidateAccessToken(accessToken)
		if err != nil {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		// Fetch user with roles
		user, err := m.userRepo.GetWithRoles(c.Request.Context(), claims.UserID)
		if err != nil {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		// Set user in context
		c.Set("user", user)
		c.Set("userID", claims.UserID)
		c.Set("email", claims.Email)
		c.Next()
	}
}

func (m *AuthMiddleware) Authorization(requiredPermission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, exists := c.Get("user")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		if !hasPermission(user.(*domain.User), requiredPermission) {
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
		if perm == "*" || perm == required {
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
