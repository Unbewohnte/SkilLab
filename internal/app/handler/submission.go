package handler

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/service"
	"log"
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
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_submission", "invalid_part_id")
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
		ErrorResponseTranslated(c, http.StatusUnauthorized, "backend_submission", "unauthorized")
		return
	}

	submissions, err := h.submissionService.GetUserSubmissions(c.Request.Context(), user.(*domain.User).ID, partID, limit)
	if err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_submission", "failed_to_get_submissions")
		return
	}

	c.JSON(http.StatusOK, submissions)
}

func (h *SubmissionHandler) GetSubmissionDetails(c *gin.Context) {
	submissionID, err := uuid.Parse(c.Param("submissionId"))
	if err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_submission", "invalid_submission_id")
		return
	}

	submission, err := h.submissionService.GetSubmissionDetails(c.Request.Context(), submissionID)
	if err != nil {
		ErrorResponseTranslated(c, http.StatusNotFound, "backend_submission", "submission_not_found")
		return
	}

	c.JSON(http.StatusOK, submission)
}

func (h *SubmissionHandler) SubmitSolution(c *gin.Context) {
	partID, err := uuid.Parse(c.Param("partId"))
	if err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_submission", "invalid_part_id")
		return
	}

	user, exists := c.Get("user")
	if !exists {
		ErrorResponseTranslated(c, http.StatusUnauthorized, "backend_submission", "unauthorized")
		return
	}
	currentUser := user.(*domain.User)

	var req struct {
		Code         string `json:"code"`
		Language     string `json:"language"`
		SaveSolution bool   `json:"saveSolution"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_submission", "invalid_request")
		return
	}

	result, err := h.partService.SubmitSolution(
		c.Request.Context(),
		currentUser.ID,
		partID,
		req.Code,
		req.Language,
	)
	if err != nil {
		log.Printf("Failed to submit solution: %s", err)
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_submission", "failed_to_grade_solution")
		return
	}

	var submissionID *uuid.UUID
	if req.SaveSolution || result.Passed {
		submission := domain.Submission{
			UserID:      currentUser.ID,
			PartID:      partID,
			Code:        req.Code,
			Score:       result.Score,
			Passed:      result.Passed,
			Language:    req.Language,
			CreatedAt:   time.Now(),
			TestResults: make([]domain.TestResult, len(result.Details)),
		}

		for i, detail := range result.Details {
			submission.TestResults[i] = domain.TestResult{
				TestCaseID:    detail.TestCaseID,
				Passed:        detail.Passed,
				Input:         detail.Input,
				Expected:      detail.Expected,
				Actual:        detail.Actual,
				ExecutionTime: detail.ExecutionTime,
				MemoryUsage:   detail.MemoryUsage,
			}
		}

		if err := h.submissionService.CreateSubmission(c.Request.Context(), &submission); err != nil {
			log.Printf("Failed to create submission: %v", err)
			c.JSON(http.StatusOK, gin.H{
				"result":    result,
				"warning":   GetTranslatedMessage(c, "backend_submission", "submission_record_failed"),
				"submitted": false,
			})
			return
		}
		submissionID = &submission.ID
	}

	response := gin.H{
		"result": gin.H{
			"Passed":         result.Passed,
			"Score":          result.Score,
			"Details":        result.Details,
			"ExecutionTime":  result.ExecutionTime,
			"MemoryUsage":    result.MemoryUsage,
			"SummaryMessage": GetTranslatedMessage(c, "frontend_submission", "all_tests_passed"),
			"StatusMessage":  GetTranslatedMessage(c, "frontend_submission", "some_tests_failed"),
			"PassedLabel":    GetTranslatedMessage(c, "frontend_submission", "passed"),
			"FailedLabel":    GetTranslatedMessage(c, "frontend_submission", "failed"),
			"ScoreLabel":     GetTranslatedMessage(c, "frontend_submission", "score"),
			"TestCasesLabel": GetTranslatedMessage(c, "frontend_submission", "test_cases_passed"),
			"ExecutionLabel": GetTranslatedMessage(c, "frontend_submission", "execution_time"),
			"MemoryLabel":    GetTranslatedMessage(c, "frontend_submission", "memory_usage"),
			"InputLabel":     GetTranslatedMessage(c, "frontend_submission", "input"),
			"ExpectedLabel":  GetTranslatedMessage(c, "frontend_submission", "expected_output"),
			"ActualLabel":    GetTranslatedMessage(c, "frontend_submission", "your_output"),
			"TestCaseLabel":  GetTranslatedMessage(c, "frontend_submission", "test_case"),
			"DetailsLabel":   GetTranslatedMessage(c, "frontend_submission", "details"),
			"SummaryLabel":   GetTranslatedMessage(c, "frontend_submission", "summary"),
		},
		"submitted": req.SaveSolution || result.Passed,
	}
	if submissionID != nil {
		response["submissionId"] = *submissionID
	}

	c.JSON(http.StatusOK, response)
}
