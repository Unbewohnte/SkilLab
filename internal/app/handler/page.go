package handler

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/pkg/locale"
	"Unbewohnte/SkilLab/internal/pkg/utils"
	"Unbewohnte/SkilLab/internal/repository"
	"Unbewohnte/SkilLab/internal/service"
	"context"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PageHandler struct {
	courseService     *service.CourseService
	userRepo          repository.UserRepository
	userService       *service.UserService
	partService       *service.PartService
	completionService *service.CompletionService
	enrollmentService *service.EnrollmentService
	adminService      *service.AdminService
}

func NewPageHandler(
	courseService *service.CourseService,
	userRepo repository.UserRepository,
	userService *service.UserService,
	partService *service.PartService,
	completionService *service.CompletionService,
	enrollmentService *service.EnrollmentService,
	adminService *service.AdminService,
) *PageHandler {
	return &PageHandler{
		courseService:     courseService,
		userRepo:          userRepo,
		userService:       userService,
		partService:       partService,
		completionService: completionService,
		enrollmentService: enrollmentService,
		adminService:      adminService,
	}
}

func (h *PageHandler) baseContext(c *gin.Context) gin.H {
	translator := c.MustGet("translator").(*locale.Translator)

	return gin.H{
		"Title":           "SkilLab", // Default title
		"IsAuthenticated": c.GetBool("isAuthenticated"),
		"User":            c.MustGet("user"),
		"CSRFToken":       c.MustGet("CSRFToken"),
		"CurrentLocale":   c.GetString("locale"),
		"T": func(section, key string) string {
			return translator.T(section, key)
		},
	}
}

func (h *PageHandler) Index(c *gin.Context) {
	// Get pagination parameters from query (only for public courses)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage := 6

	// Fetch public courses with pagination
	publicCourses, err := h.courseService.ListPublicCoursesPaginated(c.Request.Context(), page, perPage)
	if err != nil {
		publicCourses = &domain.CoursePagination{
			Courses:    []domain.Course{},
			Total:      0,
			Page:       page,
			PerPage:    perPage,
			TotalPages: 0,
		}
	}

	// Build context using helper
	ctx := h.baseContext(c)
	ctx["Title"] = "SkilLab"
	ctx["PublicCourses"] = publicCourses

	c.HTML(200, "index", ctx)
}

func (h *PageHandler) Course(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("courseId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid course ID"})
		return
	}

	var course *domain.Course
	var currentUser *domain.User

	// Check if current user is authenticated
	if c.GetBool("isAuthenticated") {
		user, _ := c.Get("user")
		if user != nil {
			currentUser = user.(*domain.User)
			// Get course with progress
			course, _ = h.courseService.GetCourseWithProgress(c.Request.Context(), courseID, currentUser.ID)
		}
	}

	// Fallback to basic course if no user or error
	if course == nil {
		course, err = h.courseService.GetCourse(c.Request.Context(), courseID)
		if err != nil {
			c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Failed to retrieve course"})
			return
		}
	}

	if currentUser != nil && course != nil {
		partIDs := make([]uuid.UUID, len(course.Parts))
		for i, part := range course.Parts {
			partIDs[i] = part.ID
		}

		completionStatus, _ := h.partService.GetPartsCompletionStatus(
			c.Request.Context(),
			currentUser.ID,
			partIDs,
		)

		for i := range course.Parts {
			course.Parts[i].IsCompleted = completionStatus[course.Parts[i].ID]
		}
	}

	course.Summary, err = utils.RenderMarkdown(course.Summary)
	if err != nil {
		course.Summary = "Error rendering markdown: " + err.Error()
	}

	// Check if current user is the creator
	var isCreator bool = false
	if c.GetBool("isAuthenticated") {
		user, _ := c.Get("user")
		if user != nil {
			isCreator = course.CreatorID == currentUser.ID
		}
	}

	// Get creator email
	var creatorEmail string
	creator, err := h.userRepo.GetByID(c.Request.Context(), course.CreatorID)
	if err == nil {
		creatorEmail = creator.Email
	}

	// Calculate next part order
	nextPartOrder := 1
	if len(course.Parts) > 0 {
		nextPartOrder = course.Parts[len(course.Parts)-1].Order + 1
	}

	// Enrollment stats
	stats, err := h.enrollmentService.GetEnrollmentStats(c.Request.Context(), courseID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to get enrollment stats"})
		return
	}

	ctx := h.baseContext(c)
	ctx["Title"] = course.Title
	ctx["Course"] = course
	ctx["CreatorEmail"] = creatorEmail
	ctx["IsCreator"] = isCreator
	ctx["NextPartOrder"] = nextPartOrder
	ctx["EnrollmentStats"] = stats

	isEnrolled := false
	user, _ := c.Get("user")
	if user.(*domain.User) != nil {
		isEnrolled, _ = h.enrollmentService.IsEnrolled(
			context.Background(),
			user.(*domain.User).ID,
			courseID,
		)
	}
	ctx["IsEnrolled"] = isEnrolled

	c.HTML(http.StatusOK, "course", ctx)
}

func (h *PageHandler) Login(c *gin.Context) {
	ctx := h.baseContext(c)
	ctx["Title"] = "Login form"

	c.HTML(200, "login", ctx)
}

func (h *PageHandler) Error(c *gin.Context, err domain.ErrorResponse) {
	ctx := h.baseContext(c)
	ctx["Title"] = err.Code
	ctx["Error"] = err

	c.HTML(err.Code, "error", ctx)
}

func (h *PageHandler) NotFound(c *gin.Context) {
	h.Error(c, domain.NewErrorResponse(http.StatusNotFound, "Not found!"))
}

func (h *PageHandler) Forbidden(c *gin.Context) {
	h.Error(c, domain.NewErrorResponse(http.StatusForbidden, "Forbidden!"))
}

func (h *PageHandler) BadRequest(c *gin.Context) {
	h.Error(c, domain.NewErrorResponse(http.StatusBadRequest, "Bad request!"))
}

func (h *PageHandler) UserProfile(c *gin.Context) {
	// Get user ID from URL
	userID, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		h.BadRequest(c)
		return
	}

	// Get the profile user
	profileUser, err := h.userRepo.GetWithRoles(c.Request.Context(), userID)
	if err != nil {
		h.NotFound(c)
		return
	}

	// Get current user (viewer)
	var currentUser *domain.User = nil
	if c.GetBool("isAuthenticated") {
		if u, exists := c.Get("user"); exists && u != nil {
			currentUser = u.(*domain.User)
		}
	}

	// Check if current user is viewing their own profile
	isOwnProfile := currentUser != nil && currentUser.ID == profileUser.ID

	// Get user statistics
	var stats *domain.UserStatistics
	if h.userService != nil {
		stats, _ = h.userService.GetUserStatistics(c.Request.Context(), profileUser.ID)
	}

	// If stats are nil, initialize with zero values
	if stats == nil {
		stats = &domain.UserStatistics{}
	}

	ctx := h.baseContext(c)
	ctx["Title"] = "Profile: " + profileUser.Email
	ctx["CurrentUser"] = currentUser
	ctx["ProfileUser"] = profileUser
	ctx["IsOwnProfile"] = isOwnProfile
	ctx["Stats"] = stats

	c.HTML(http.StatusOK, "profile", ctx)
}

func (h *PageHandler) Registration(c *gin.Context) {
	ctx := h.baseContext(c)
	ctx["Title"] = "Registration form"

	c.HTML(200, "registration", ctx)
}

func (h *PageHandler) About(c *gin.Context) {
	ctx := h.baseContext(c)
	ctx["Title"] = "About SkilLab"

	c.HTML(200, "about", ctx)
}

func (h *PageHandler) CourseCreation(c *gin.Context) {
	ctx := h.baseContext(c)
	ctx["Title"] = "Course Creation Form"

	c.HTML(200, "courseCreation", ctx)
}

func (h *PageHandler) CourseEdit(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("courseId"))
	if err != nil {
		h.BadRequest(c)
		return
	}

	// Get course with parts
	course, err := h.courseService.GetCourse(c.Request.Context(), courseID)
	if err != nil {
		h.NotFound(c)
		return
	}

	ctx := h.baseContext(c)
	ctx["Course"] = course

	c.HTML(200, "courseEdit", ctx)
}

func (h *PageHandler) Part(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("courseId"))
	if err != nil {
		h.NotFound(c)
		return
	}

	partID, err := uuid.Parse(c.Param("partId"))
	if err != nil {
		h.NotFound(c)
		return
	}

	// Get course
	course, err := h.courseService.GetCourse(c.Request.Context(), courseID)
	if err != nil {
		h.NotFound(c)
		return
	}

	// Safely handle user authentication
	var isCreator bool = false
	var currentUser *domain.User = nil
	if c.GetBool("isAuthenticated") {
		u, _ := c.Get("user")
		if u != nil {
			currentUser = u.(*domain.User)
			isCreator = course.CreatorID == currentUser.ID
		}
	}

	// Get part with test cases and completion status
	var part *domain.Part
	if currentUser != nil {
		part, _ = h.partService.GetFull(
			c.Request.Context(),
			partID,
			currentUser.ID,
		)

		// Auto-complete content parts
		if part != nil && part.Type == domain.PartTypeContent {
			if err := h.completionService.RecordCompletionIfNeeded(
				c.Request.Context(),
				currentUser.ID,
				part.ID,
				part.Type,
			); err != nil {
				log.Printf("Failed to record completion: %v", err)
			} else {
				// Update status immediately
				part.IsCompleted = true
			}
		}
	} else {
		part, _ = h.partService.GetFull(c.Request.Context(), partID, uuid.Nil)
	}

	// Create media map for markdown rendering
	mediaMap := make(map[string]utils.MediaInfo)
	for _, media := range part.Media {
		mediaMap[media.ID.String()] = utils.MediaInfo{
			ID:       media.ID.String(),
			Type:     string(media.MediaType),
			MimeType: media.MimeType,
			FileName: media.FileName,
		}
	}

	content, err := utils.RenderMarkdownWithMedia(part.Content, mediaMap, "/api/v1/media")
	if err != nil {
		// Fallback to basic rendering
		content, _ = utils.RenderMarkdown(part.Content)
	}
	part.Content = content

	// Get completion stats (for creators)
	var completionRate float64
	var completedCount, totalUsers int64
	var recentCompletions []domain.Completion
	if isCreator {
		stats, err := h.partService.GetCompletionStats(c.Request.Context(), partID)
		if err == nil {
			completionRate = stats.CompletionRate
			completedCount = stats.CompletedCount
			totalUsers = stats.TotalUsers
		}

		recentCompletions, _ = h.partService.GetRecentCompletions(
			c.Request.Context(),
			partID,
			5,
		)
	}

	ctx := h.baseContext(c)
	ctx["Title"] = part.Title
	ctx["Course"] = course
	ctx["Part"] = part
	ctx["IsCreator"] = isCreator
	ctx["CompletionRate"] = completionRate
	ctx["CompletedCount"] = completedCount
	ctx["TotalUsers"] = totalUsers
	ctx["RecentCompletions"] = recentCompletions

	isEnrolled := false
	user, _ := c.Get("user")
	if user.(*domain.User) != nil {
		isEnrolled, _ = h.enrollmentService.IsEnrolled(
			context.Background(),
			user.(*domain.User).ID,
			courseID,
		)
	}
	ctx["IsEnrolled"] = isEnrolled

	c.HTML(http.StatusOK, "part", ctx)
}

func (h *PageHandler) PartEdit(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("courseId"))
	if err != nil {
		h.NotFound(c)
		return
	}

	partID, err := uuid.Parse(c.Param("partId"))
	if err != nil {
		h.NotFound(c)
		return
	}

	// Get course
	course, err := h.courseService.GetCourse(c.Request.Context(), courseID)
	if err != nil {
		h.NotFound(c)
		return
	}

	// Get part with test cases
	part, err := h.partService.GetFull(c.Request.Context(), partID, c.MustGet("user").(*domain.User).ID)
	if err != nil {
		h.NotFound(c)
		return
	}

	// Safely handle user authentication
	var isCreator bool
	var user *domain.User
	if u, exists := c.Get("user"); exists && u != nil {
		if userObj, ok := u.(*domain.User); ok {
			user = userObj
			isCreator = course.CreatorID == user.ID
		}
	}

	ctx := h.baseContext(c)
	ctx["Title"] = "Edit Part: " + part.Title
	ctx["Course"] = course
	ctx["Part"] = part
	ctx["IsCreator"] = isCreator

	c.HTML(http.StatusOK, "partEdit", ctx)
}

func (h *PageHandler) AdminPanel(c *gin.Context) {
	stats, err := h.adminService.GetStats(c.Request.Context())
	if err != nil {
		log.Printf("Failed to get stats for admin page: %s", err)
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to get admin statistics"})
		return
	}

	activities, err := h.adminService.GetRecentActivities(c.Request.Context(), 10)
	if err != nil {
		log.Printf("Failed to get recent activities for admin page: %s", err)
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to get recent activities"})
		return
	}

	ctx := h.baseContext(c)
	ctx["Activities"] = activities
	ctx["Stats"] = stats
	ctx["Title"] = "Admin panel"

	c.HTML(http.StatusOK, "admin", ctx)
}
