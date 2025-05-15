package app

import (
	"Unbewohnte/SkilLab/internal/app/handler"
	"Unbewohnte/SkilLab/internal/app/middleware"
	"Unbewohnte/SkilLab/internal/pkg/jwt"
	"path/filepath"

	"github.com/gin-gonic/gin"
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

func NewRouter(wdir string, tokenManager *jwt.TokenManager, handlers Handlers) *gin.Engine {
	router := gin.Default()

	// Static files and templates setup
	router.Static("/static", filepath.Join(wdir, "web/static"))
	router.LoadHTMLGlob(filepath.Join(wdir, "web/templates/*")) // Recursive template loading

	// API Routes
	api := router.Group("/api/v1")
	{
		api.POST("/register", handlers.authHandler.Register)
		api.POST("/login", handlers.authHandler.Login)
	}

	// router.GET("/courses/:courseId", handlers.pageHandler.ServeCoursePage)
	courseGroup := router.Group("/courses")
	courseGroup.Use(middleware.JWTAuthorization(tokenManager))
	{
		courseGroup.POST("",
			middleware.Authorization("course.create"),
			handlers.courseHandler.CreateCourse)

		courseGroup.PUT("/:id",
			middleware.Authorization("course.edit"),
			handlers.courseHandler.UpdateCourse)
	}

	router.GET("/users/:userId", handlers.pageHandler.ServeUserPage)

	// Admin routes
	// adminGroup := router.Group("/admin")
	// adminGroup.Use(middleware.JWTAuthorization(tokenManager))
	// adminGroup.Use(middleware.Authorization("user.manage"))
	// {
	// 	adminGroup.GET("/users", handlers.AdminHandler.ListUsers)
	// }

	router.GET("/", func(c *gin.Context) {
		c.HTML(200, "index", gin.H{
			"Title": "SkilLab",
		})
	})

	router.GET("/registration", func(c *gin.Context) {
		c.HTML(200, "registration", gin.H{
			"Title": "Registration form",
		})
	})

	router.GET("/login", func(c *gin.Context) {
		c.HTML(200, "login", gin.H{
			"Title": "Login form",
		})
	})

	router.GET("/404", func(c *gin.Context) {
		c.HTML(200, "404", gin.H{
			"Title": "Not found!",
		})
	})

	router.GET("/about", func(c *gin.Context) {
		c.HTML(200, "about", gin.H{
			"Title": "About",
		})
	})

	router.GET("/course/create", func(c *gin.Context) {
		c.HTML(200, "courseCreation", gin.H{
			"Title": "Create course",
		})
	})

	router.GET("/course/edit", func(c *gin.Context) {
		c.HTML(200, "course", gin.H{
			"Title": "Edit course",
		})
	})

	router.GET("/admin/panel", func(c *gin.Context) {
		c.HTML(200, "controlPanel", gin.H{
			"Title": "Control panel",
		})
	})

	return router
}
