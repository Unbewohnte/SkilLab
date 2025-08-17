package middleware

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/pkg/jwt"
	"Unbewohnte/SkilLab/internal/repository"
	"Unbewohnte/SkilLab/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AuthMiddleware struct {
	db                *gorm.DB
	tm                *jwt.TokenManager
	userRepo          repository.UserRepository
	courseService     *service.CourseService
	partService       *service.PartService
	enrollmentService *service.EnrollmentService
}

func NewAuthMiddleware(
	db *gorm.DB,
	tm *jwt.TokenManager,
	courseService *service.CourseService,
	partService *service.PartService,
	enrollmentService *service.EnrollmentService,
) *AuthMiddleware {
	return &AuthMiddleware{
		db:                db,
		tm:                tm,
		userRepo:          repository.NewUserRepository(db),
		courseService:     courseService,
		partService:       partService,
		enrollmentService: enrollmentService,
	}
}

func (m *AuthMiddleware) JWTAuthorization() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Allow OPTIONS requests to pass through for CORS preflight
		if c.Request.Method == "OPTIONS" {
			c.Next()
			return
		}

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

func (m *AuthMiddleware) RequiresPermOrOwnerCourse(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, exists := c.Get("user")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		// First check if user has the required permission
		if hasPermission(user.(*domain.User), permission) {
			c.Next()
			return
		}

		// If not, check if user is the course owner
		courseID, err := uuid.Parse(c.Param("courseId"))
		if err != nil {
			// For part routes, try to get course from part
			if partID, err := uuid.Parse(c.Param("partId")); err == nil {
				part, err := m.partService.GetPart(c.Request.Context(), partID)
				if err == nil {
					courseID = part.CourseID
				}
			}

			if courseID == uuid.Nil {
				c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Invalid course ID"})
				return
			}
		}

		isOwner, err := m.courseService.IsCourseCreator(c.Request.Context(), courseID, user.(*domain.User).ID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Failed to verify ownership"})
			return
		}

		if isOwner {
			c.Next()
			return
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
	}
}

func (m *AuthMiddleware) GetUserFromToken(c *gin.Context) *domain.User {
	claims, err := m.tm.GetClaimsFromRequest(c.Request)
	if err != nil {
		return nil
	}

	user, err := m.userRepo.GetByID(c.Request.Context(), claims.UserID)
	if err != nil {
		return nil
	}

	return user
}

// RequiresCourseEnrollment checks if user is enrolled in the course or is the creator
func (m *AuthMiddleware) RequiresCourseEnrollment() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get course ID from path
		courseIDStr := c.Param("courseId")
		courseID, err := uuid.Parse(courseIDStr)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid course ID"})
			return
		}

		// Get user from context
		user, exists := c.Get("user")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, domain.ErrorResponse{Message: "Unauthorized"})
			return
		}
		currentUser := user.(*domain.User)

		// Check if user is course creator
		isCreator, err := m.courseService.IsCourseCreator(c, courseID, currentUser.ID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to verify course ownership"})
			return
		}
		if isCreator {
			c.Next()
			return
		}

		// Check if user is enrolled
		isEnrolled, err := m.enrollmentService.IsEnrolled(c, currentUser.ID, courseID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to verify enrollment"})
			return
		}
		if !isEnrolled {
			c.AbortWithStatusJSON(http.StatusForbidden, domain.ErrorResponse{Message: "You are not enrolled in this course"})
			return
		}

		c.Next()
	}
}
