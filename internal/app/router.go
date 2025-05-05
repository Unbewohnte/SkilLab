package app

import (
	"Unbewohnte/SkilLab/internal/app/handler"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

type Handlers struct {
	authHandler *handler.AuthHandler
	pageHandler *handler.PageHandler
}

func NewHandlers(auth *handler.AuthHandler, page *handler.PageHandler) Handlers {
	return Handlers{
		authHandler: auth,
		pageHandler: page,
	}
}

func NewRouter(wdir string, handlers Handlers) *gin.Engine {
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

	// Pages
	router.GET("/courses/:courseId", handlers.pageHandler.ServeCoursePage)
	router.GET("/users/:userId", handlers.pageHandler.ServeUserPage)

	router.GET("/", func(c *gin.Context) {
		c.HTML(200, "index.html", gin.H{
			"Title": "SkilLab",
		})
	})

	router.GET("/register", func(c *gin.Context) {
		c.HTML(200, "register.html", gin.H{
			"Title": "Registration form",
		})
	})

	router.GET("/login", func(c *gin.Context) {
		c.HTML(200, "login.html", gin.H{
			"Title": "Login form",
		})
	})

	router.GET("/404", func(c *gin.Context) {
		c.HTML(200, "404.html", gin.H{
			"Title": "Not found!",
		})
	})

	router.GET("/about", func(c *gin.Context) {
		c.HTML(200, "about.html", gin.H{
			"Title": "About",
		})
	})

	router.GET("/course/create", func(c *gin.Context) {
		c.HTML(200, "courseCreation.html", gin.H{
			"Title": "Create course",
		})
	})

	router.GET("/course/edit", func(c *gin.Context) {
		c.HTML(200, "course.html", gin.H{
			"Title": "Edit course",
		})
	})

	router.GET("/admin/panel", func(c *gin.Context) {
		c.HTML(200, "controlPanel.html", gin.H{
			"Title": "Control panel",
		})
	})

	return router
}
