package app

import (
	"Unbewohnte/SkilLab/internal/app/handler"
	"Unbewohnte/SkilLab/internal/app/middleware"
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/pkg/jwt"
	"Unbewohnte/SkilLab/internal/pkg/locale"
	"Unbewohnte/SkilLab/internal/repository"
	"Unbewohnte/SkilLab/internal/service"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Handlers struct {
	authHandler       *handler.AuthHandler
	pageHandler       *handler.PageHandler
	courseHandler     *handler.CourseHandler
	codeHandler       *handler.CodeHandler
	submissionHandler *handler.SubmissionHandler
	enrollmentHandler *handler.EnrollmentHandler
	partHandler       *handler.PartHandler
	adminHandler      *handler.AdminHandler
	localeHandler     *handler.LocaleHandler
}

func NewHandlers(
	auth *handler.AuthHandler,
	page *handler.PageHandler,
	course *handler.CourseHandler,
	code *handler.CodeHandler,
	submission *handler.SubmissionHandler,
	enrollment *handler.EnrollmentHandler,
	partHandler *handler.PartHandler,
	adminHandler *handler.AdminHandler,
	localeHandler *handler.LocaleHandler,
) Handlers {
	return Handlers{
		authHandler:       auth,
		pageHandler:       page,
		courseHandler:     course,
		codeHandler:       code,
		submissionHandler: submission,
		enrollmentHandler: enrollment,
		partHandler:       partHandler,
		adminHandler:      adminHandler,
		localeHandler:     localeHandler,
	}
}

type Services struct {
	CourseService     *service.CourseService
	PartService       *service.PartService
	EnrollmentService *service.EnrollmentService
	UserService       *service.UserService
}

func NewServices(
	courseService *service.CourseService,
	partService *service.PartService,
	enrollmentService *service.EnrollmentService,
	userService *service.UserService,
) Services {
	return Services{
		CourseService:     courseService,
		PartService:       partService,
		EnrollmentService: enrollmentService,
		UserService:       userService,
	}
}

func NewRouter(
	webPath string,
	localesPath string,
	db *gorm.DB,
	tokenManager *jwt.TokenManager,
	handlers Handlers,
	services Services,
	translator *locale.Translator,
	allowedOrigins []string,
) *gin.Engine {
	router := gin.Default()

	// CORS configuration. The frontend is served by this same binary, so
	// cross-origin access is off unless explicitly configured.
	corsConfig := cors.Config{
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "X-CSRF-Token"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}
	if len(allowedOrigins) > 0 {
		corsConfig.AllowOriginFunc = func(origin string) bool {
			return slices.Contains(allowedOrigins, origin)
		}
	}
	router.Use(cors.New(corsConfig))

	// Static files and templates setup
	router.Static("/static", filepath.Join(webPath, "static"))
	// router.LoadHTMLGlob(filepath.Join(webPath, "templates", "*"))

	// Recursively find all .html files in templates directory
	var templateFiles []string
	err := filepath.Walk(filepath.Join(webPath, "templates"),
		func(path string, info fs.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if !info.IsDir() && strings.HasSuffix(info.Name(), ".html") {
				templateFiles = append(templateFiles, path)
			}
			return nil
		})
	if err != nil {
		log.Fatalf("Failed to walk templates directory: %v", err)
	}

	tmpl := template.Must(
		template.New("").
			Funcs(template.FuncMap{
				"safeHTML": func(s string) template.HTML {
					return template.HTML(s)
				},
				"add": func(a, b int) int {
					return a + b
				},
				"sub": func(a, b int) int {
					return a - b
				},
				"min": func(a, b int) int {
					if a < b {
						return a
					} else {
						return b
					}
				},
				"max": func(a, b int) int {
					if a > b {
						return a
					} else {
						return b
					}
				},
				"seq": func(start, end int) []int {
					size := end - start + 1
					result := make([]int, size)
					for i := 0; i < size; i++ {
						result[i] = start + i
					}
					return result
				},
				"formatFileSize": func(bytes int64) string {
					if bytes < 1024 {
						return fmt.Sprintf("%d B", bytes)
					} else if bytes < 1024*1024 {
						return fmt.Sprintf("%.1f KB", float64(bytes)/1024)
					} else {
						return fmt.Sprintf("%.1f MB", float64(bytes)/1024/1024)
					}
				},
			}).
			ParseFiles(templateFiles...),
	)
	router.SetHTMLTemplate(tmpl)

	authMiddleware := middleware.NewAuthMiddleware(
		db,
		tokenManager,
		services.CourseService,
		services.PartService,
		services.EnrollmentService,
	)
	csrfMiddleware := middleware.CSRFMiddleware(tokenManager)
	localeMiddleware := middleware.LocaleMiddleware(translator)

	// Common context handler for auth state
	authContext := func(c *gin.Context) {
		isAuthenticated := false
		var user *domain.User = nil
		var csrfToken string = ""

		// Try to get user from token
		user = authMiddleware.GetUserFromToken(c)
		if user != nil {
			isAuthenticated = true
			// Generate CSRF token for authenticated users
			if token, err := tokenManager.GenerateCSRFToken(user.ID); err == nil {
				csrfToken = token
			}
		} else {
			// Generate guest CSRF token for anonymous users
			if token, err := tokenManager.GenerateCSRFToken(uuid.Nil); err == nil {
				csrfToken = token
			}
		}

		c.Set("isAuthenticated", isAuthenticated)
		c.Set("user", user)
		c.Set("CSRFToken", csrfToken) // Always set CSRF token
		c.Next()
	}

	// Locale middleware for ALL routes
	router.Use(localeMiddleware)

	// Public API routes
	publicAPI := router.Group("/api/v1")
	{
		publicAPI.POST("/register", handlers.authHandler.Register)
		publicAPI.POST("/login", handlers.authHandler.Login)
		publicAPI.POST("/logout", handlers.authHandler.Logout)
		publicAPI.POST("/locale", handlers.localeHandler.SetLocale)
		publicAPI.GET("/verify-email", handlers.authHandler.VerifyEmail)
		publicAPI.POST("/forgot-password", handlers.authHandler.RequestPasswordReset)
		publicAPI.POST("/reset-password", handlers.authHandler.ResetPassword)
		publicAPI.POST("/resend-verification", handlers.authHandler.ResendVerificationEmail)
		publicAPI.HEAD("/username/:username", handlers.authHandler.CheckUsernameAvailability)
	}

	// Protected API routes
	authAPI := router.Group("/api/v1")
	authAPI.Use(authMiddleware.JWTAuthorization(), csrfMiddleware)
	{
		authAPI.GET("/current-user", handlers.authHandler.GetCurrentUser)
		authAPI.PATCH("/users/me/username", handlers.authHandler.UpdateUsername)

		authAPI.POST("/courses",
			authMiddleware.Authorization("courses.create"),
			handlers.courseHandler.CreateCourse)

		authAPI.PUT("/courses/:courseId",
			authMiddleware.RequiresPermOrOwnerCourse("courses.edit"),
			handlers.courseHandler.UpdateCourse)

		authAPI.DELETE("/courses/:courseId",
			authMiddleware.RequiresPermOrOwnerCourse("courses.delete"),
			handlers.courseHandler.DeleteCourse)

		authAPI.POST("/courses/:courseId/files", handlers.courseHandler.AddFile)
		authAPI.PUT("/courses/:courseId/files/:fileId", handlers.courseHandler.UpdateFile)
		authAPI.DELETE("/courses/:courseId/files/:fileId", handlers.courseHandler.DeleteFile)
		authAPI.PUT("/courses/:courseId/thumbnail", handlers.courseHandler.UpdateThumbnail)

		authAPI.POST("/parts/:partId/files",
			authMiddleware.RequiresPermOrOwnerCourse("courses.edit"),
			handlers.courseHandler.AddPartFiles)

		authAPI.PUT("/parts/:partId",
			authMiddleware.RequiresPermOrOwnerCourse("courses.edit"),
			handlers.courseHandler.UpdatePart)

		authAPI.DELETE("/parts/:partId",
			authMiddleware.RequiresPermOrOwnerCourse("courses.delete"),
			handlers.courseHandler.DeletePart)

		authAPI.POST("/execute",
			authMiddleware.RequiresPerm("code.execute"),
			handlers.codeHandler.ExecuteCode)

		authAPI.GET("/parts/:partId/submissions", handlers.submissionHandler.GetSubmissions)
		authAPI.GET("/submissions/:submissionId", handlers.submissionHandler.GetSubmissionDetails)

		authAPI.POST("/parts/:partId/submit", handlers.submissionHandler.SubmitSolution)

		authAPI.PUT("/users/me", handlers.authHandler.UpdateProfile)
		authAPI.PUT("/users/me/email", handlers.authHandler.UpdateEmail)
		authAPI.PUT("/users/me/password", handlers.authHandler.ChangePassword)
		authAPI.DELETE("/users/me", handlers.authHandler.DeleteAccount)

		authAPI.GET("/parts/:partId/files/:fileId/download", handlers.courseHandler.DownloadPartFile)

		authAPI.DELETE("/parts/:partId/files/:fileId",
			authMiddleware.RequiresPermOrOwnerCourse("courses.delete"),
			handlers.courseHandler.DeletePartFile,
		)

		authAPI.POST("/parts/:partId/media", handlers.partHandler.AddMedia)
		authAPI.GET("/media/:mediaId", handlers.partHandler.GetMedia)
		authAPI.DELETE("/media/:mediaId", handlers.partHandler.DeleteMedia)

		authAPI.POST("/courses/:courseId/enroll", handlers.enrollmentHandler.Enroll)
		authAPI.DELETE("/courses/:courseId/unenroll", handlers.enrollmentHandler.Unenroll)
		authAPI.GET("/courses/:courseId/enrollment", handlers.enrollmentHandler.CheckEnrollment)
		authAPI.GET("/courses/:courseId/enrollments/count", handlers.enrollmentHandler.GetEnrollmentCount)
		authAPI.GET("/courses/:courseId/enrollments/users", handlers.enrollmentHandler.GetEnrolledUsers)
		authAPI.GET("/courses/:courseId/enrollments/stats", handlers.enrollmentHandler.GetEnrollmentStats)

		authAPI.GET("/parts/:partId/quiz/questions", handlers.partHandler.GetQuizQuestions)
		authAPI.POST("/parts/:partId/quiz/submit", handlers.partHandler.SubmitQuiz)
		authAPI.GET("/parts/:partId/quiz/submissions", handlers.partHandler.GetUserQuizSubmissions)
	}

	// Public page routes
	public := router.Group("/")
	public.Use(authContext)
	{
		public.GET("/", handlers.pageHandler.Index)
		public.GET("/login", handlers.pageHandler.Login)
		public.GET("/registration", handlers.pageHandler.Registration)
		public.GET("/about", handlers.pageHandler.About)
		public.GET("/courses/:courseId", handlers.pageHandler.Course)
		public.GET("/courses/:courseId/files/:fileId", handlers.courseHandler.DownloadFile)
		public.GET("/courses/:courseId/thumbnail", handlers.courseHandler.GetThumbnail)
		public.GET("/courses/:courseId/parts/:partId", handlers.pageHandler.Part) // Enrollment protection is handled in the template
		public.GET("/forgot-password", handlers.pageHandler.ForgotPassword)
		public.GET("/reset-password", handlers.pageHandler.ResetPassword)
	}

	// Protected page routes (authenticated users with site.view)
	protected := router.Group("/")
	protected.Use(
		authContext,
		authMiddleware.JWTAuthorization(),
		authMiddleware.RequiresView(),
	)
	{
		protected.GET("/course/create",
			authMiddleware.RequiresPerm("courses.create"),
			handlers.pageHandler.CourseCreation,
		)

		protected.GET("/courses/:courseId/edit",
			authMiddleware.RequiresPermOrOwnerCourse("courses.edit"),
			handlers.pageHandler.CourseEdit,
		)

		protected.GET("/users/:userId", handlers.pageHandler.UserProfile)

		protected.GET("/courses/:courseId/parts/:partId/edit",
			authMiddleware.RequiresPermOrOwnerCourse("courses.edit"),
			handlers.pageHandler.PartEdit,
		)
	}

	adminGroup := router.Group("/admin")
	adminGroup.Use(
		authContext,
		authMiddleware.JWTAuthorization(),
		authMiddleware.RequiresPerm("*"), // Which only admins have
	)
	{
		adminHandler := handler.NewAdminHandler(
			service.NewAdminService(
				repository.NewAdminRepository(db),
				repository.NewUserRepository(db),
			),
			services.UserService,
			service.NewRoleService(repository.NewRoleRepository(db)),
			services.CourseService,
			services.EnrollmentService,
		)

		adminGroup.GET("/", handlers.pageHandler.AdminPanel)

		// API endpoints for admin actions
		adminAPI := adminGroup.Group("/api")
		{
			adminAPI.PUT("/users/:id", adminHandler.UpdateUser)
			adminAPI.DELETE("/users/:id", adminHandler.DeleteUser)

			adminAPI.PUT("/courses/:id/basic-info", adminHandler.UpdateCourseBasicInfo)
			adminAPI.DELETE("/courses/:id", adminHandler.DeleteCourse)
			adminAPI.GET("/courses/:id/details", adminHandler.GetCourseDetails)

			// SMTP diagnostics. Restricted to admins: an open endpoint here
			// would let anonymous callers use the instance as a mail relay.
			adminAPI.GET("/test-email", handlers.authHandler.TestEmail)
		}
	}

	return router
}
