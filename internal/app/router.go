package app

import (
	"Unbewohnte/SkilLab/internal/app/handler"
	"Unbewohnte/SkilLab/internal/app/middleware"
	"Unbewohnte/SkilLab/internal/pkg/jwt"
	"path/filepath"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handlers struct {
	authHandler   *handler.AuthHandler
	pageHandler   *handler.PageHandler
	courseHandler *handler.CourseHandler
}

func NewHandlers(auth *handler.AuthHandler, page *handler.PageHandler, course *handler.CourseHandler) Handlers {
	return Handlers{
		authHandler:   auth,
		pageHandler:   page,
		courseHandler: course,
	}
}

func NewRouter(wdir string, db *gorm.DB, tokenManager *jwt.TokenManager, handlers Handlers) *gin.Engine {
	router := gin.Default()

	// CORS configuration
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:8080"}, // Update with your frontend origin
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Static files and templates setup
	router.Static("/static", filepath.Join(wdir, "web/static"))
	router.LoadHTMLGlob(filepath.Join(wdir, "web/templates/*"))

	// Common context handler for auth state
	authContext := func(c *gin.Context) {
		isAuthenticated := false
		email := ""

		if claims, err := tokenManager.GetClaimsFromRequest(c.Request); err == nil {
			isAuthenticated = true
			email = claims.Email
		}

		c.Set("isAuthenticated", isAuthenticated)
		c.Set("userEmail", email)
		c.Next()
	}

	authMiddleware := middleware.NewAuthMiddleware(db, tokenManager)

	// Public routes
	public := router.Group("/")
	public.Use(authContext)
	{
		public.GET("/", handlers.pageHandler.Index)
		public.GET("/login", handlers.pageHandler.Login)
		public.GET("/registration", handlers.pageHandler.Registration)
		public.GET("/about", handlers.pageHandler.About)
		public.GET("/404", handlers.pageHandler.NotFound)
	}

	// API routes
	api := router.Group("/api/v1")
	{
		api.POST("/register", handlers.authHandler.Register)
		api.POST("/login", handlers.authHandler.Login)
		api.POST("/logout", handlers.authHandler.Logout)
		api.GET("/current-user", authMiddleware.JWTAuthorization(tokenManager), handlers.authHandler.GetCurrentUser)
	}

	// Protected routes (authenticated users with site.view)
	protected := router.Group("/")
	protected.Use(
		authContext,
		authMiddleware.JWTAuthorization(tokenManager),
		authMiddleware.RequiresView(),
	)
	{
		// protected.GET("/course/create", handlers.pageHandler.CourseCreation)
		// protected.GET("/course/edit", handlers.pageHandler.CourseEdit)
		// protected.GET("/admin/panel", handlers.pageHandler.ControlPanel)
		protected.GET("/users/:userId", handlers.pageHandler.UserProfile)
		protected.GET("/protected", handlers.pageHandler.About)
	}

	// Course management routes
	courseGroup := router.Group("/courses")
	courseGroup.Use(
		authContext,
		authMiddleware.JWTAuthorization(tokenManager),
		authMiddleware.RequiresView(),
	)
	{
		courseGroup.POST("",
			authMiddleware.Authorization("course.create"),
			handlers.courseHandler.CreateCourse)

		courseGroup.PUT("/:id",
			authMiddleware.Authorization("course.edit"),
			handlers.courseHandler.UpdateCourse)
	}

	return router
}
