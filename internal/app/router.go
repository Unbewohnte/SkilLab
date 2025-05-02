package app

import (
	"Unbewohnte/SkilLab/internal/app/handler"

	"github.com/gin-gonic/gin"
)

func NewRouter(authHandler *handler.AuthHandler) *gin.Engine {
	router := gin.Default()

	// Auth routes
	router.POST("/register", authHandler.Register)
	router.POST("/login", authHandler.Login)

	return router
}
