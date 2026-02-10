package handler

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/pkg/locale"
	"Unbewohnte/SkilLab/internal/pkg/utils"
	"Unbewohnte/SkilLab/internal/repository"
	"Unbewohnte/SkilLab/internal/service"
	"encoding/json"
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
	roleService       *service.RoleService
}

func NewPageHandler(
	courseService *service.CourseService,
	userRepo repository.UserRepository,
	userService *service.UserService,
	partService *service.PartService,
	completionService *service.CompletionService,
	enrollmentService *service.EnrollmentService,
	adminService *service.AdminService,
	roleService *service.RoleService,
) *PageHandler {
	return &PageHandler{
		courseService:     courseService,
		userRepo:          userRepo,
		userService:       userService,
		partService:       partService,
		completionService: completionService,
		enrollmentService: enrollmentService,
		adminService:      adminService,
		roleService:       roleService,
	}
}

func (h *PageHandler) baseContext(c *gin.Context) gin.H {
	translator := c.MustGet("translator").(*locale.Translator)

	return gin.H{
		"Title":           "SkilLab", // Default title (can be overridden)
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
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage := 6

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

	ctx := h.baseContext(c)
	ctx["Title"] = GetTranslatedMessage(c, "backend_page", "title_home")
	ctx["PublicCourses"] = publicCourses

	c.HTML(200, "index", ctx)
}

func (h *PageHandler) Course(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("courseId"))
	if err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_page", "invalid_course_id")
		return
	}

	var course *domain.Course
	var currentUser *domain.User

	if c.GetBool("isAuthenticated") {
		user, _ := c.Get("user")
		if user != nil {
			if userObj, ok := user.(*domain.User); ok {
				currentUser = userObj
				course, _ = h.courseService.GetCourseWithProgress(c.Request.Context(), courseID, currentUser.ID)
			}
		}
	}

	if course == nil {
		var errGet error
		course, errGet = h.courseService.GetCourse(c.Request.Context(), courseID)
		if errGet != nil {
			ErrorResponseTranslated(c, http.StatusBadRequest, "backend_page", "failed_to_retrieve_course")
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
		course.Summary = GetTranslatedMessage(c, "backend_page", "error_rendering_markdown") + ": " + err.Error()
	}

	var isCreator bool = false
	if currentUser != nil {
		isCreator = course.CreatorID == currentUser.ID
	}

	var creatorEmail string
	creator, err := h.userRepo.GetByID(c.Request.Context(), course.CreatorID)
	if err == nil {
		creatorEmail = creator.Email
	}

	nextPartOrder := 1
	if len(course.Parts) > 0 {
		nextPartOrder = course.Parts[len(course.Parts)-1].Order + 1
	}

	stats, err := h.enrollmentService.GetEnrollmentStats(c.Request.Context(), courseID)
	if err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_page", "failed_to_get_enrollment_stats")
		return
	}

	ctx := h.baseContext(c)
	ctx["Title"] = course.Title // Keep dynamic title
	ctx["Course"] = course
	ctx["CreatorEmail"] = creatorEmail
	ctx["IsCreator"] = isCreator
	ctx["NextPartOrder"] = nextPartOrder
	ctx["EnrollmentStats"] = stats

	isEnrolled := false
	if currentUser != nil {
		isEnrolled, _ = h.enrollmentService.IsEnrolled(
			c.Request.Context(), // Use c.Request.Context() instead of context.Background()
			currentUser.ID,
			courseID,
		)
	}
	ctx["IsEnrolled"] = isEnrolled

	c.HTML(http.StatusOK, "course", ctx)
}

func (h *PageHandler) Login(c *gin.Context) {
	ctx := h.baseContext(c)
	ctx["Title"] = GetTranslatedMessage(c, "backend_page", "title_login")
	c.HTML(200, "login", ctx)
}

func (h *PageHandler) Error(c *gin.Context, err domain.ErrorResponse) {
	ctx := h.baseContext(c)
	ctx["Title"] = err.Code
	ctx["Error"] = err
	c.HTML(err.Code, "error", ctx)
}

func (h *PageHandler) NotFound(c *gin.Context) {
	h.Error(c, domain.NewErrorResponse(http.StatusNotFound, GetTranslatedMessage(c, "backend_page", "not_found")))
}

func (h *PageHandler) Forbidden(c *gin.Context) {
	h.Error(c, domain.NewErrorResponse(http.StatusForbidden, GetTranslatedMessage(c, "backend_page", "forbidden")))
}

func (h *PageHandler) BadRequest(c *gin.Context) {
	h.Error(c, domain.NewErrorResponse(http.StatusBadRequest, GetTranslatedMessage(c, "backend_page", "bad_request")))
}

func (h *PageHandler) UserProfile(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		h.BadRequest(c)
		return
	}

	profileUser, err := h.userRepo.GetWithRoles(c.Request.Context(), userID)
	if err != nil {
		h.NotFound(c)
		return
	}

	var currentUser *domain.User = nil
	if c.GetBool("isAuthenticated") {
		if u, exists := c.Get("user"); exists && u != nil {
			if userObj, ok := u.(*domain.User); ok {
				currentUser = userObj
			}
		}
	}

	isOwnProfile := currentUser != nil && currentUser.ID == profileUser.ID

	var stats *domain.UserStatistics
	if h.userService != nil {
		stats, _ = h.userService.GetUserStatistics(c.Request.Context(), profileUser.ID)
	}

	if stats == nil {
		stats = &domain.UserStatistics{}
	}

	ctx := h.baseContext(c)
	ctx["Title"] = GetTranslatedMessage(c, "backend_page", "title_profile") + ": " + profileUser.Email
	ctx["CurrentUser"] = currentUser
	ctx["ProfileUser"] = profileUser
	ctx["IsOwnProfile"] = isOwnProfile
	ctx["Stats"] = stats

	c.HTML(http.StatusOK, "profile", ctx)
}

func (h *PageHandler) Registration(c *gin.Context) {
	ctx := h.baseContext(c)
	ctx["Title"] = GetTranslatedMessage(c, "backend_page", "title_registration")
	c.HTML(200, "registration", ctx)
}

func (h *PageHandler) About(c *gin.Context) {
	ctx := h.baseContext(c)
	ctx["Title"] = GetTranslatedMessage(c, "backend_page", "title_about")
	c.HTML(200, "about", ctx)
}

func (h *PageHandler) CourseCreation(c *gin.Context) {
	ctx := h.baseContext(c)
	ctx["Title"] = GetTranslatedMessage(c, "backend_page", "title_create_course")
	c.HTML(200, "courseCreation", ctx)
}

func (h *PageHandler) CourseEdit(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("courseId"))
	if err != nil {
		h.BadRequest(c)
		return
	}

	course, err := h.courseService.GetCourse(c.Request.Context(), courseID)
	if err != nil {
		h.NotFound(c)
		return
	}

	// Safely get current user
	var currentUser *domain.User
	if c.GetBool("isAuthenticated") {
		if u, exists := c.Get("user"); exists && u != nil {
			if userObj, ok := u.(*domain.User); ok {
				currentUser = userObj
			}
		}
	}

	ctx := h.baseContext(c)
	ctx["Course"] = course
	if currentUser != nil {
		ctx["Title"] = GetTranslatedMessage(c, "backend_page", "title_edit_course")
	} else {
		ctx["Title"] = "Edit Course"
	}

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

	course, err := h.courseService.GetCourse(c.Request.Context(), courseID)
	if err != nil {
		h.NotFound(c)
		return
	}

	var isCreator bool = false
	var currentUser *domain.User = nil
	if c.GetBool("isAuthenticated") {
		u, _ := c.Get("user")
		if u != nil {
			if userObj, ok := u.(*domain.User); ok {
				currentUser = userObj
				isCreator = course.CreatorID == currentUser.ID
			}
		}
	}

	var part *domain.Part
	if currentUser != nil {
		part, _ = h.partService.GetFull(
			c.Request.Context(),
			partID,
			currentUser.ID,
		)

		if part != nil && part.Type == domain.PartTypeContent {
			if err := h.completionService.RecordCompletionIfNeeded(
				c.Request.Context(),
				currentUser.ID,
				part.ID,
				part.Type,
			); err != nil {
				log.Printf("Failed to record completion: %v", err)
			} else {
				part.IsCompleted = true
			}
		}
	} else {
		part, _ = h.partService.GetFull(c.Request.Context(), partID, uuid.Nil)
	}

	if part == nil {
		h.NotFound(c)
		return
	}

	// Get all parts for this course ordered by position
	allParts, err := h.partService.GetPartsByCourseID(c.Request.Context(), courseID)
	if err != nil {
		log.Printf("Failed to get parts for course %s: %v", courseID, err)
		// Don't fail the whole request, just continue without previous/next navigation
		allParts = nil
	}

	// Determine previous and next parts
	var previousPart, nextPart *domain.Part
	// Find current part's position (will not enter loop if allParts is nil - so it's safe)
	for i, p := range allParts {
		if p.ID == partID {
			if i > 0 {
				previousPart = &allParts[i-1]
			}
			if i < len(allParts)-1 {
				nextPart = &allParts[i+1]
			}
			break
		}
	}

	// Get quiz questions if this is a quiz part
	var quizQuestions []domain.QuizQuestion
	if part.Type == domain.PartTypeQuiz {
		quizQuestions, err = h.partService.GetQuizQuestions(c.Request.Context(), partID)
		if err != nil {
			log.Printf("Failed to get quiz questions for part %s: %v", partID, err)
			// Don't fail the whole page, just continue without questions
		}
	}

	// Get quiz submissions if user is authenticated and this is a quiz part
	var quizSubmissions []domain.QuizSubmission
	var totalQuestions int
	if currentUser != nil && part.Type == domain.PartTypeQuiz {
		quizSubmissions, err = h.partService.GetUserQuizSubmissions(c.Request.Context(), currentUser.ID, partID, 5)
		if err != nil {
			log.Printf("Failed to get quiz submissions for part %s: %v", partID, err)
			// Don't fail the whole page, just continue without submissions
		}
		totalQuestions = len(quizQuestions)
	}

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
		content, _ = utils.RenderMarkdown(part.Content)
	}
	part.Content = content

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
	ctx["QuizQuestions"] = quizQuestions
	ctx["QuizSubmissions"] = quizSubmissions
	ctx["TotalQuestions"] = totalQuestions
	ctx["PreviousPart"] = previousPart
	ctx["NextPart"] = nextPart

	isEnrolled := false
	if currentUser != nil {
		isEnrolled, _ = h.enrollmentService.IsEnrolled(
			c.Request.Context(),
			currentUser.ID,
			courseID,
		)
	}
	ctx["IsEnrolled"] = isEnrolled

	// Render the part template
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

	course, err := h.courseService.GetCourse(c.Request.Context(), courseID)
	if err != nil {
		h.NotFound(c)
		return
	}

	// Safely get current user for PartEdit (this endpoint should require authentication)
	var currentUser *domain.User
	if c.GetBool("isAuthenticated") {
		if u, exists := c.Get("user"); exists && u != nil {
			if userObj, ok := u.(*domain.User); ok {
				currentUser = userObj
			}
		}
	}

	// If not authenticated, redirect to login or show forbidden
	if currentUser == nil {
		h.Forbidden(c)
		return
	}

	part, err := h.partService.GetFull(c.Request.Context(), partID, currentUser.ID)
	if err != nil {
		h.NotFound(c)
		return
	}

	isCreator := course.CreatorID == currentUser.ID

	ctx := h.baseContext(c)
	ctx["Title"] = GetTranslatedMessage(c, "backend_page", "title_edit_part") + ": " + part.Title
	ctx["Course"] = course
	ctx["Part"] = part
	ctx["IsCreator"] = isCreator

	c.HTML(http.StatusOK, "partEdit", ctx)
}

func (h *PageHandler) AdminPanel(c *gin.Context) {
	// Admin panel should require authentication
	if !c.GetBool("isAuthenticated") {
		h.Forbidden(c)
		return
	}

	ctx := c.Request.Context()

	// Get admin stats
	stats, err := h.adminService.GetStats(ctx)
	if err != nil {
		log.Printf("Failed to get admin stats: %s", err)
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_page", "failed_to_get_admin_stats")
		return
	}

	// Get user growth for last 30 days
	userGrowth, err := h.adminService.GetUserGrowth(ctx, 30)
	if err != nil {
		log.Printf("Failed to get user growth data: %s", err)
		userGrowth = []domain.GrowthData{}
	}
	stats.UserGrowth = userGrowth

	// Get recent activities
	activities, err := h.adminService.GetRecentActivities(ctx, 10)
	if err != nil {
		log.Printf("Failed to get recent activities: %s", err)
		activities = []domain.AdminAction{}
	}

	// Get all users for the users tab
	users, err := h.userService.GetAllUsers(ctx)
	if err != nil {
		log.Printf("Failed to get users: %s", err)
		users = []domain.User{}
	}

	// Get all roles for user editing
	roles, err := h.roleService.GetAllRoles(ctx)
	if err != nil {
		log.Printf("Failed to get roles: %s", err)
		roles = []domain.Role{}
	}

	if stats.PopularCourses == nil {
		stats.PopularCourses = []domain.PopularCourse{}
	}

	// Get ALL courses for admin panel (not just public or user-specific)
	allCourses, err := h.courseService.GetAll(ctx)
	if err != nil {
		log.Printf("Failed to get all courses: %s", err)
		allCourses = []domain.Course{}
	}

	// Enhance courses with additional data needed for admin view
	coursesForTemplate := make([]map[string]interface{}, len(allCourses))
	for i, course := range allCourses {
		// Get creator name
		creator, err := h.userRepo.GetByID(ctx, course.CreatorID)
		creatorName := "Unknown"
		if err == nil && creator != nil {
			creatorName = creator.Email
		}

		// Get enrollment count
		enrollmentStats, err := h.enrollmentService.GetEnrollmentStats(ctx, course.ID)
		if err != nil {
			enrollmentStats = &domain.EnrollmentStats{
				TotalEnrollments: 0,
			}
		}

		coursesForTemplate[i] = map[string]interface{}{
			"ID":          course.ID,
			"Title":       course.Title,
			"CreatorName": creatorName,
			"CreatedAt":   course.CreatedAt,
			"Enrollments": enrollmentStats.TotalEnrollments,
		}
	}

	// Convert users to JSON for JavaScript usage
	usersJSON, err := json.Marshal(users)
	if err != nil {
		log.Printf("Failed to marshal users to JSON: %s", err)
		usersJSON = []byte("[]")
	}

	templateCtx := h.baseContext(c)
	templateCtx["Title"] = GetTranslatedMessage(c, "backend_page", "title_admin_panel")
	templateCtx["Stats"] = stats
	templateCtx["Activities"] = activities
	templateCtx["Users"] = users
	templateCtx["AllRoles"] = roles
	templateCtx["UsersJSON"] = string(usersJSON)
	templateCtx["Courses"] = coursesForTemplate
	templateCtx["PopularCourses"] = stats.PopularCourses

	c.HTML(http.StatusOK, "admin", templateCtx)
}

// ForgotPassword renders the forgot password page
func (h *PageHandler) ForgotPassword(c *gin.Context) {
	// This page doesn't require authentication
	ctx := h.baseContext(c)
	ctx["Title"] = GetTranslatedMessage(c, "login", "forgot_password")

	c.HTML(http.StatusOK, "forgotPassword", ctx)
}

// ResetPassword renders the reset password page with token validation
func (h *PageHandler) ResetPassword(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		c.Redirect(http.StatusTemporaryRedirect, "/forgot-password")
		return
	}

	ctx := h.baseContext(c)
	ctx["Title"] = GetTranslatedMessage(c, "login", "reset_password")
	ctx["Token"] = token

	c.HTML(http.StatusOK, "resetPassword", ctx)
}
