package handler

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/service"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PartHandler struct {
	partService *service.PartService
}

func NewPartHandler(partService *service.PartService) *PartHandler {
	return &PartHandler{
		partService: partService,
	}
}

type QuizQuestionRequest struct {
	ID       string `json:"id,omitempty"`
	Question string `json:"question"`
	Type     string `json:"type"`
	Options  []struct {
		ID        string `json:"id,omitempty"`
		Text      string `json:"text"`
		IsCorrect bool   `json:"isCorrect"`
	} `json:"options"`
}

type QuizSubmissionRequest struct {
	Answers map[string]string `json:"answers"` // questionID -> answer
}

func (h *PartHandler) AddMedia(c *gin.Context) {
	partID, err := uuid.Parse(c.Param("partId"))
	if err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_part", "invalid_part_id")
		return
	}

	fileHeader, err := c.FormFile("media")
	if err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_part", "media_file_required")
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_part", "failed_to_read_media_file")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_part", "failed_to_read_media_content")
		return
	}

	mimeType := http.DetectContentType(data)

	media, err := h.partService.AddMedia(c.Request.Context(), partID, fileHeader.Filename, data, mimeType)
	if err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_part", "failed_to_add_media")
		return
	}

	c.JSON(http.StatusCreated, media)
}

func (h *PartHandler) GetMedia(c *gin.Context) {
	mediaID, err := uuid.Parse(c.Param("mediaId"))
	if err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_part", "invalid_media_id")
		return
	}

	media, err := h.partService.GetMedia(c.Request.Context(), mediaID)
	if err != nil {
		log.Printf("GetMedia: Failed to get %s: %s", mediaID, err)
		ErrorResponseTranslated(c, http.StatusNotFound, "backend_part", "media_not_found")
		return
	}

	c.Header("Content-Type", media.MimeType)
	c.Header("Content-Disposition", fmt.Sprintf("inline; filename=%s", media.FileName))
	c.Data(http.StatusOK, media.MimeType, media.Data)
}

func (h *PartHandler) DeleteMedia(c *gin.Context) {
	mediaID, err := uuid.Parse(c.Param("mediaId"))
	if err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_part", "invalid_media_id")
		return
	}

	if err := h.partService.DeleteMedia(c.Request.Context(), mediaID); err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_part", "failed_to_delete_media")
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *PartHandler) GetQuizQuestions(c *gin.Context) {
	partID, err := uuid.Parse(c.Param("partId"))
	if err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_part", "invalid_part_id")
		return
	}

	questions, err := h.partService.GetQuizQuestions(c.Request.Context(), partID)
	if err != nil {
		log.Printf("Failed to get quiz questions: %v", err)
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_part", "failed_to_get_questions")
		return
	}

	c.JSON(http.StatusOK, questions)
}

func (h *PartHandler) SubmitQuiz(c *gin.Context) {
	partID, err := uuid.Parse(c.Param("partId"))
	if err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_part", "invalid_part_id")
		return
	}

	user, exists := c.Get("user")
	if !exists {
		ErrorResponseTranslated(c, http.StatusUnauthorized, "backend_part", "unauthorized")
		return
	}

	currentUser := user.(*domain.User)

	var req QuizSubmissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_part", "invalid_request")
		return
	}

	// Convert string keys to UUIDs
	answers := make(map[uuid.UUID]string)
	for k, v := range req.Answers {
		id, err := uuid.Parse(k)
		if err != nil {
			ErrorResponseTranslated(c, http.StatusBadRequest, "backend_part", "invalid_question_id")
			return
		}
		answers[id] = v
	}

	result, err := h.partService.SubmitQuiz(c.Request.Context(), currentUser.ID, partID, answers)
	if err != nil {
		log.Printf("Failed to submit quiz: %v", err)
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_part", "failed_to_grade_quiz")
		return
	}

	// Transform result for frontend
	type QuestionResult struct {
		QuestionID    string `json:"questionId"`
		Question      string `json:"question"`
		Type          string `json:"type"`
		UserAnswer    string `json:"userAnswer"`
		Correct       bool   `json:"correct"`
		CorrectAnswer string `json:"correctAnswer,omitempty"`
	}

	type QuizResultResponse struct {
		Score     int              `json:"score"`
		Passed    bool             `json:"passed"`
		Total     int              `json:"total"`
		Questions []QuestionResult `json:"questions"`
	}

	questions := make([]QuestionResult, 0, len(result.Questions))
	for _, q := range result.Questions {
		questions = append(questions, QuestionResult{
			QuestionID:    q.QuestionID.String(),
			Question:      q.Question,
			Type:          string(q.Type),
			UserAnswer:    q.UserAnswer,
			Correct:       q.Correct,
			CorrectAnswer: q.CorrectAnswer,
		})
	}

	response := QuizResultResponse{
		Score:     result.Score,
		Passed:    result.Passed,
		Total:     result.Total,
		Questions: questions,
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"result":  response,
	})
}

func (h *PartHandler) GetUserQuizSubmissions(c *gin.Context) {
	partID, err := uuid.Parse(c.Param("partId"))
	if err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_part", "invalid_part_id")
		return
	}

	user, exists := c.Get("user")
	if !exists {
		ErrorResponseTranslated(c, http.StatusUnauthorized, "backend_part", "unauthorized")
		return
	}

	currentUser := user.(*domain.User)

	limit := 10
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	submissions, err := h.partService.GetUserQuizSubmissions(c.Request.Context(), currentUser.ID, partID, limit)
	if err != nil {
		log.Printf("Failed to get quiz submissions: %v", err)
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_part", "failed_to_get_submissions")
		return
	}

	c.JSON(http.StatusOK, submissions)
}
