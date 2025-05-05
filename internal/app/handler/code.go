package handler

import (
	"Unbewohnte/SkilLab/internal/service"
)

type CodeHandler struct {
	codeService service.CodeService
}

// func (h *CodeHandler) ExecuteCode(c *gin.Context) {
// 	var req domain.CodeExecutionRequest
// 	if err := c.ShouldBindJSON(&req); err != nil {
// 		c.JSON(400, gin.H{"error": "invalid request"})
// 		return
// 	}

// 	result, err := h.codeService.Execute(req)
// 	if err != nil {
// 		c.JSON(500, gin.H{"error": err.Error()})
// 		return
// 	}

// 	c.JSON(200, result)
// }
