package handler

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/service"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type SubmissionHandler struct {
	submissionService *service.SubmissionService
	partService       *service.PartService
}

func NewSubmissionHandler(
	submissionService *service.SubmissionService,
	partService *service.PartService,
) *SubmissionHandler {
	return &SubmissionHandler{
		submissionService: submissionService,
		partService:       partService,
	}
}

func (h *SubmissionHandler) GetSubmissions(c *gin.Context) {
	partID, err := uuid.Parse(c.Param("partId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid part ID"})
		return
	}

	limit := 10
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, domain.ErrorResponse{Message: "Unauthorized"})
		return
	}

	submissions, err := h.submissionService.GetUserSubmissions(c.Request.Context(), user.(*domain.User).ID, partID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to get submissions"})
		return
	}

	c.JSON(http.StatusOK, submissions)
}

func (h *SubmissionHandler) GetSubmissionDetails(c *gin.Context) {
	submissionID, err := uuid.Parse(c.Param("submissionId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid submission ID"})
		return
	}

	submission, err := h.submissionService.GetSubmissionDetails(c.Request.Context(), submissionID)
	if err != nil {
		c.JSON(http.StatusNotFound, domain.ErrorResponse{Message: "Submission not found"})
		return
	}

	c.JSON(http.StatusOK, submission)
}

// func (h *SubmissionHandler) SubmitSolution(c *gin.Context) {
// 	partID, err := uuid.Parse(c.Param("partId"))
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid part ID"})
// 		return
// 	}

// 	user, exists := c.Get("user")
// 	if !exists {
// 		c.JSON(http.StatusUnauthorized, domain.ErrorResponse{Message: "Unauthorized"})
// 		return
// 	}
// 	userID := user.(*domain.User).ID

// 	var req struct {
// 		Code         string `json:"code"`
// 		Language     string `json:"language"`
// 		SaveSolution bool   `json:"saveSolution"`
// 	}
// 	if err := c.ShouldBindJSON(&req); err != nil {
// 		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid request"})
// 		return
// 	}

// 	// Grade the solution with language
// 	result, err := h.partService.SubmitSolution(
// 		c.Request.Context(),
// 		userID,
// 		partID,
// 		req.Code,
// 		req.Language, // Pass language
// 	)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to grade solution"})
// 		return
// 	}

// 	// Create submission record
// 	submission := domain.Submission{
// 		UserID:      userID,
// 		PartID:      partID,
// 		Code:        req.Code,
// 		Score:       result.Score,
// 		Passed:      result.Passed,
// 		Language:    req.Language,
// 		CreatedAt:   time.Now(),
// 		TestResults: result.Details,
// 	}

// 	// Save submission if requested or if passed
// 	if req.SaveSolution || result.Passed {
// 		err = h.submissionService.CreateSubmission(c.Request.Context(), &submission)
// 		if err != nil {
// 			// Log error but don't fail the request
// 			// Consider logging this error
// 		}
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"result":    result,
// 		"submitted": req.SaveSolution || result.Passed,
// 	})
// }

func (h *SubmissionHandler) SubmitSolution(c *gin.Context) {
	partID, err := uuid.Parse(c.Param("partId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid part ID"})
		return
	}

	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, domain.ErrorResponse{Message: "Unauthorized"})
		return
	}
	userID := user.(*domain.User).ID

	var req struct {
		Code         string `json:"code"`
		Language     string `json:"language"`
		SaveSolution bool   `json:"saveSolution"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid request"})
		return
	}

	// Grade the solution
	result, err := h.partService.SubmitSolution(
		c.Request.Context(),
		userID,
		partID,
		req.Code,
		req.Language,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to grade solution"})
		return
	}

	// Create submission record only if requested or passed
	var submissionID *uuid.UUID
	if req.SaveSolution || result.Passed {
		submission := domain.Submission{
			UserID:      userID,
			PartID:      partID,
			Code:        req.Code,
			Score:       result.Score,
			Passed:      result.Passed,
			Language:    req.Language,
			CreatedAt:   time.Now(),
			TestResults: result.Details,
		}

		if err := h.submissionService.CreateSubmission(c.Request.Context(), &submission); err != nil {
			// Log error but don't fail the request
			c.JSON(http.StatusOK, gin.H{
				"result":    result,
				"warning":   "Submission record failed to save",
				"submitted": false,
			})
			return
		}
		submissionID = &submission.ID
	}

	response := gin.H{
		"result":    result,
		"submitted": req.SaveSolution || result.Passed,
	}
	if submissionID != nil {
		response["submissionId"] = *submissionID
	}

	c.JSON(http.StatusOK, response)
}
