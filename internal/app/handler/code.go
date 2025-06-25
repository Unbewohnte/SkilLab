package handler

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/service"
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CodeHandler struct {
	codeService *service.CodeService
}

func NewCodeHandler(codeService *service.CodeService) *CodeHandler {
	return &CodeHandler{codeService: codeService}
}

func (h *CodeHandler) ExecuteCode(c *gin.Context) {
	var req domain.CodeExecutionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid request"})
		return
	}

	// Get user from context
	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, domain.ErrorResponse{Message: "Unauthorized"})
		return
	}

	// Add user to context
	ctx := context.WithValue(c.Request.Context(), "userID", user.(*domain.User).ID)

	result, err := h.codeService.ExecuteCode(ctx, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Execution failed"})
		return
	}

	c.JSON(http.StatusOK, result)
}
