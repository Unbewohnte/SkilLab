package handler

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/pkg/utils"
	"Unbewohnte/SkilLab/internal/repository"
	"Unbewohnte/SkilLab/internal/service"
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
}

func NewPageHandler(
	courseService *service.CourseService,
	userRepo repository.UserRepository,
	userService *service.UserService,
	partService *service.PartService,
	completionService *service.CompletionService) *PageHandler {
	return &PageHandler{
		courseService:     courseService,
		userRepo:          userRepo,
		userService:       userService,
		partService:       partService,
		completionService: completionService,
	}
}

func (h *PageHandler) Index(c *gin.Context) {
	isAuthenticated := c.GetBool("isAuthenticated")
	user, _ := c.Get("user")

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

	c.HTML(200, "index", gin.H{
		"Title":           "SkilLab",
		"IsAuthenticated": isAuthenticated,
		"User":            user,
		"PublicCourses":   publicCourses,
	})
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

	c.HTML(http.StatusOK, "course", gin.H{
		"Course":          course,
		"CreatorEmail":    creatorEmail,
		"IsCreator":       isCreator,
		"NextPartOrder":   nextPartOrder,
		"IsAuthenticated": c.GetBool("isAuthenticated"),
		"User":            currentUser,
	})
}

func (h *PageHandler) Login(c *gin.Context) {
	c.HTML(200, "login", gin.H{
		"Title":           "Login form",
		"IsAuthenticated": c.MustGet("isAuthenticated").(bool),
		"User":            c.MustGet("user"),
	})
}

func (h *PageHandler) Error(c *gin.Context, err domain.ErrorResponse) {
	c.HTML(err.Code, "error", gin.H{
		"Title":           err.Code,
		"IsAuthenticated": c.MustGet("isAuthenticated").(bool),
		"User":            c.MustGet("user"),
		"Error":           err,
	})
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

	c.HTML(http.StatusOK, "profile", gin.H{
		"Title":           "Profile: " + profileUser.Email,
		"IsAuthenticated": c.GetBool("isAuthenticated"),
		"CurrentUser":     currentUser,
		"ProfileUser":     profileUser,
		"IsOwnProfile":    isOwnProfile,
		"Stats":           stats,
	})
}

func (h *PageHandler) Registration(c *gin.Context) {
	c.HTML(200, "registration", gin.H{
		"Title":           "Registration form",
		"IsAuthenticated": c.MustGet("isAuthenticated").(bool),
		"User":            c.MustGet("user"),
	})
}

func (h *PageHandler) About(c *gin.Context) {
	c.HTML(200, "about", gin.H{
		"Title":           "About",
		"IsAuthenticated": c.MustGet("isAuthenticated").(bool),
		"User":            c.MustGet("user"),
	})
}

func (h *PageHandler) CourseCreation(c *gin.Context) {
	c.HTML(200, "courseCreation", gin.H{
		"Title":           "Course Creation Form",
		"IsAuthenticated": c.MustGet("isAuthenticated").(bool),
		"User":            c.MustGet("user"),
	})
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

	c.HTML(200, "courseEdit", gin.H{
		"Title":           "Edit Course: " + course.Title,
		"IsAuthenticated": c.MustGet("isAuthenticated").(bool),
		"User":            c.MustGet("user"),
		"Course":          course,
	})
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
		part, _ = h.partService.GetPartWithTestCasesAndStatus(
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
		part, _ = h.partService.GetPartWithTestCases(c.Request.Context(), partID)
	}

	part.Content, err = utils.RenderMarkdown(part.Content)
	if err != nil {
		// Handle error or keep original content
		part.Content = "Error rendering markdown: " + err.Error()
	}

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

		recentCompletions, _ = h.partService.GetRecentCompletions(c.Request.Context(), partID, 5)
	}

	c.HTML(http.StatusOK, "part", gin.H{
		"Title":             part.Title,
		"IsAuthenticated":   c.GetBool("isAuthenticated"),
		"User":              currentUser,
		"Course":            course,
		"Part":              part,
		"IsCreator":         isCreator,
		"CompletionRate":    completionRate,
		"CompletedCount":    completedCount,
		"TotalUsers":        totalUsers,
		"RecentCompletions": recentCompletions,
	})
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
	part, err := h.partService.GetPartWithTestCases(c.Request.Context(), partID)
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

	c.HTML(http.StatusOK, "partEdit", gin.H{
		"Title":           "Edit Part: " + part.Title,
		"IsAuthenticated": c.GetBool("isAuthenticated"),
		"User":            user,
		"Course":          course,
		"Part":            part,
		"IsCreator":       isCreator,
	})
}
