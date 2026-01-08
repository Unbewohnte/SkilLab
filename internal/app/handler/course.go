package handler

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/repository"
	"Unbewohnte/SkilLab/internal/service"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CourseHandler struct {
	courseService *service.CourseService
	partService   *service.PartService
	userRepo      repository.UserRepository
}

func NewCourseHandler(courseService *service.CourseService, userRepo repository.UserRepository, partService *service.PartService) *CourseHandler {
	return &CourseHandler{courseService: courseService, userRepo: userRepo, partService: partService}
}

func (h *CourseHandler) CreateCourse(c *gin.Context) {
	user, exists := c.Get("user")
	if !exists {
		ErrorResponseTranslated(c, http.StatusUnauthorized, "backend_course", "unauthorized")
		return
	}

	if err := c.Request.ParseMultipartForm(32 << 20); err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_course", "failed_to_parse_form")
		return
	}

	title := c.PostForm("title")
	summary := c.PostForm("summary")
	public := c.PostForm("public") == "true"
	tags := c.PostFormArray("tags")

	partsJSON := c.PostForm("parts")
	var parts []service.PartRequest
	if partsJSON != "" {
		if err := json.Unmarshal([]byte(partsJSON), &parts); err != nil {
			ErrorResponseTranslated(c, http.StatusBadRequest, "backend_course", "invalid_parts_format")
			return
		}
	}

	var thumbnailData []byte
	var thumbnailMimeType string

	file, header, err := c.Request.FormFile("thumbnail")
	if err == nil {
		defer file.Close()

		thumbnailData, err = io.ReadAll(file)
		if err != nil {
			ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_course", "failed_to_read_thumbnail")
			return
		}

		thumbnailMimeType = http.DetectContentType(thumbnailData)
		if !isImageMimeType(thumbnailMimeType) {
			ErrorResponseTranslated(c, http.StatusBadRequest, "backend_course", "thumbnail_must_be_image")
			return
		}
	} else if err != http.ErrMissingFile {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_course", "failed_to_process_thumbnail")
		return
	}

	req := service.CreateCourseRequest{
		CreatorID: user.(*domain.User).ID,
		Title:     title,
		Summary:   summary,
		Public:    public,
		Tags:      tags,
		Parts:     parts,
	}

	if header != nil && thumbnailData != nil {
		req.Thumbnail = service.ThumbnailData{
			FileName: header.Filename,
			Data:     thumbnailData,
			MimeType: thumbnailMimeType,
		}
	}

	course, err := h.courseService.CreateCourse(c.Request.Context(), req)
	if err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_course", "failed_to_create_course")
		return
	}

	c.JSON(http.StatusCreated, course)
}

func (h *CourseHandler) GetThumbnail(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("courseId"))
	if err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_course", "invalid_course_id")
		return
	}

	thumbnail, err := h.courseService.GetThumbnail(c.Request.Context(), courseID)
	if err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_course", "failed_to_get_thumbnail")
		return
	}

	if thumbnail == nil {
		ErrorResponseTranslated(c, http.StatusNotFound, "backend_course", "thumbnail_not_found")
		return
	}

	c.Header("Content-Type", thumbnail.MimeType)
	c.Header("Content-Disposition", fmt.Sprintf("inline; filename=\"thumbnail%s\"", filepath.Ext(thumbnail.MimeType)))
	c.Data(http.StatusOK, thumbnail.MimeType, thumbnail.Data)
}

func isImageMimeType(mimeType string) bool {
	imageTypes := []string{
		"image/jpeg", "image/png", "image/gif", "image/webp",
		"image/svg+xml", "image/bmp", "image/tiff",
	}
	for _, imgType := range imageTypes {
		if mimeType == imgType {
			return true
		}
	}
	return false
}

func (h *CourseHandler) UpdateThumbnail(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("courseId"))
	if err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_course", "invalid_course_id")
		return
	}

	if err := c.Request.ParseMultipartForm(10 << 20); err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_course", "failed_to_parse_form")
		return
	}

	file, header, err := c.Request.FormFile("thumbnail")
	if err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_course", "thumbnail_required")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_course", "failed_to_read_thumbnail")
		return
	}

	mimeType := http.DetectContentType(data)
	if !isImageMimeType(mimeType) {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_course", "thumbnail_must_be_image")
		return
	}

	thumbnailData := service.ThumbnailData{
		FileName: header.Filename,
		Data:     data,
		MimeType: mimeType,
	}

	if err := h.courseService.UpdateCourseThumbnail(c.Request.Context(), courseID, thumbnailData); err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_course", "failed_to_update_thumbnail")
		return
	}

	c.Status(http.StatusOK)
}

func (h *CourseHandler) UpdateCourse(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("courseId"))
	if err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_course", "invalid_course_id")
		return
	}

	var req domain.UpdateCourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_course", "invalid_request")
		return
	}

	if err := h.courseService.UpdateCourse(c.Request.Context(), courseID, req); err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_course", "failed_to_update_course")
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success"})
}

func (h *CourseHandler) DeleteCourse(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("courseId"))
	if err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_course", "invalid_course_id")
		return
	}

	if _, exists := c.Get("user"); !exists {
		ErrorResponseTranslated(c, http.StatusUnauthorized, "backend_course", "unauthorized")
		return
	}

	if err := h.courseService.DeleteCourse(c.Request.Context(), courseID); err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_course", "failed_to_delete_course")
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *CourseHandler) ListCourses(c *gin.Context) {
	courses, err := h.courseService.ListPublicCourses(c.Request.Context())
	if err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_course", "failed_to_list_courses")
		return
	}

	if user, exists := c.Get("user"); exists {
		userCourses, err := h.courseService.ListUserCourses(c.Request.Context(), user.(*domain.User).ID)
		if err != nil {
			ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_course", "failed_to_list_user_courses")
			return
		}
		courses = append(courses, userCourses...)
	}

	c.JSON(http.StatusOK, courses)
}

type TestCaseRequest struct {
	ID             uuid.UUID `json:"id"`
	Input          string    `json:"input"`
	ExpectedOutput string    `json:"expectedOutput"`
	Visible        bool      `json:"visible"`
}

type PartUpdateRequest struct {
	Title     string                `json:"title"`
	Content   string                `json:"content"`
	Order     int                   `json:"order"`
	Type      string                `json:"type"`
	TestCases []TestCaseRequest     `json:"testCases"`
	Questions []QuizQuestionRequest `json:"questions,omitempty"`
}

func (h *CourseHandler) UpdatePart(c *gin.Context) {
	partIDStr := c.Param("partId")
	log.Printf("Received request to update part with ID: %s", partIDStr)
	partID, err := uuid.Parse(partIDStr)
	if err != nil {
		log.Printf("Invalid part ID format: %s, error: %v", partIDStr, err)
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_course", "invalid_part_id")
		return
	}

	var req PartUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("Failed to bind JSON request for part update: %v", err)
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_course", "invalid_request")
		return
	}

	log.Printf("Successfully parsed request for part update. Title: %s, Type: %s, Order: %d, TestCasesCount: %d, QuestionsCount: %d",
		req.Title, req.Type, req.Order, len(req.TestCases), len(req.Questions))

	var testCases []domain.TestCase
	for _, tc := range req.TestCases {
		testCases = append(testCases, domain.TestCase{
			ID:             tc.ID,
			Input:          tc.Input,
			ExpectedOutput: tc.ExpectedOutput,
			Visible:        tc.Visible,
		})
	}

	log.Printf("Converted %d test cases for part update", len(testCases))

	// Convert questions if present
	var quizQuestions []domain.QuizQuestion
	if req.Type == "quiz" && req.Questions != nil {
		for _, q := range req.Questions {
			question := domain.QuizQuestion{
				Question: q.Question,
				Type:     domain.QuestionType(q.Type),
			}

			if q.ID != "" {
				id, err := uuid.Parse(q.ID)
				if err != nil {
					log.Printf("Invalid question ID: %s", q.ID)
				} else {
					question.ID = id
				}
			}

			for _, opt := range q.Options {
				option := domain.QuizOption{
					Text:      opt.Text,
					IsCorrect: opt.IsCorrect,
				}

				if opt.ID != "" {
					id, err := uuid.Parse(opt.ID)
					if err != nil {
						log.Printf("Invalid option ID: %s", opt.ID)
					} else {
						option.ID = id
					}
				}

				question.Options = append(question.Options, option)
			}

			quizQuestions = append(quizQuestions, question)
		}
	}

	if err := h.partService.UpdatePart(
		c.Request.Context(),
		partID,
		req.Title,
		req.Content,
		domain.PartType(req.Type),
		req.Order,
		testCases,
		quizQuestions, // Pass the quiz questions
	); err != nil {
		log.Printf("Failed to update part in service: partID=%s, error=%v", partID, err)
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_course", "failed_to_update_part")
		return
	}

	log.Printf("Successfully updated part: %s", partID)
	updatedPart, err := h.partService.GetWithTestCasesAndFiles(c.Request.Context(), partID)
	if err != nil {
		log.Printf("Failed to fetch updated part after update: partID=%s, error=%v", partID, err)
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_course", "failed_to_get_updated_part")
		return
	}

	// If it's a quiz part, get the questions as well
	if updatedPart.Type == domain.PartTypeQuiz {
		questions, err := h.partService.GetQuizQuestions(c.Request.Context(), partID)
		if err != nil {
			log.Printf("Failed to get quiz questions after update: %v", err)
		} else {
			updatedPart.QuizQuestions = questions
		}
	}

	log.Printf("Successfully fetched updated part with test cases and files: %s", partID)
	c.JSON(http.StatusOK, updatedPart)
}

func (h *CourseHandler) DeletePart(c *gin.Context) {
	partID, err := uuid.Parse(c.Param("partId"))
	if err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_course", "invalid_part_id")
		return
	}

	if err := h.partService.DeletePart(c.Request.Context(), partID); err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_course", "failed_to_delete_part")
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *CourseHandler) AddFile(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("courseId"))
	if err != nil {
		log.Printf("AddFile: Invalid course ID format: %s", c.Param("courseId"))
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_course", "invalid_course_id")
		return
	}
	log.Printf("AddFile: Attempting to add file for course ID: %s", courseID.String())

	fileHeader, err := c.FormFile("file")
	if err != nil {
		log.Printf("AddFile: Failed to retrieve file from form (courseID: %s): %v", courseID.String(), err)
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_course", "file_required_or_read_error")
		return
	}
	log.Printf("AddFile: Retrieved file header - Name: %s, Size: %d", fileHeader.Filename, fileHeader.Size)

	fileData, err := fileHeader.Open()
	if err != nil {
		log.Printf("AddFile: Failed to open uploaded file (courseID: %s, filename: %s): %v", courseID.String(), fileHeader.Filename, err)
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_course", "failed_to_read_file")
		return
	}
	defer func() {
		if closeErr := fileData.Close(); closeErr != nil {
			log.Printf("AddFile: Error closing uploaded file (courseID: %s, filename: %s): %v", courseID.String(), fileHeader.Filename, closeErr)
		}
	}()

	content, err := io.ReadAll(fileData)
	if err != nil {
		log.Printf("AddFile: Failed to read uploaded file content (courseID: %s, filename: %s): %v", courseID.String(), fileHeader.Filename, err)
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_course", "failed_to_read_file_content")
		return
	}
	log.Printf("AddFile: Successfully read file content, size: %d bytes", len(content))

	visibility := domain.FileVisibilityPrivate
	if c.PostForm("fileVisibility") == "public" {
		visibility = domain.FileVisibilityPublic
	}

	fileName := c.PostForm("fileName")
	if filepath.Ext(fileName) == "" {
		fileName = fileName + filepath.Ext(fileHeader.Filename)
	}

	req := domain.AddFileRequest{
		Name:       fileName,
		Visibility: visibility,
	}

	log.Printf("AddFile: Calling service.AddFile (courseID: %s, filename: %s, visibility: %s)", courseID.String(), req.Name, visibility)

	addedFile, err := h.courseService.AddFile(c.Request.Context(), courseID, req, content)
	if err != nil {
		log.Printf("AddFile: Service failed to add file (courseID: %s, filename: %s): %v", courseID.String(), req.Name, err)
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_course", "failed_to_add_file")
		return
	}

	log.Printf("AddFile: Successfully added file, ID: %s; Name: %s", addedFile.ID.String(), addedFile.Name)
	c.JSON(http.StatusCreated, addedFile)
}

func (h *CourseHandler) UpdateFile(c *gin.Context) {
	fileID, err := uuid.Parse(c.Param("fileId"))
	if err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_course", "invalid_file_id")
		return
	}

	var req domain.UpdateFileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_course", "invalid_request")
		return
	}

	if err := h.courseService.UpdateFile(c.Request.Context(), fileID, req); err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_course", "failed_to_update_file")
		return
	}

	c.Status(http.StatusOK)
}

func (h *CourseHandler) DeleteFile(c *gin.Context) {
	fileID, err := uuid.Parse(c.Param("fileId"))
	if err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_course", "invalid_file_id")
		return
	}

	if err := h.courseService.DeleteFile(c.Request.Context(), fileID); err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_course", "failed_to_delete_file")
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *CourseHandler) DownloadFile(c *gin.Context) {
	fileID, err := uuid.Parse(c.Param("fileId"))
	if err != nil {
		log.Printf("DownloadFile: Invalid file ID format: %s", c.Param("fileId"))
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_course", "invalid_file_id")
		return
	}
	log.Printf("DownloadFile: Attempting to download file ID: %s", fileID.String())

	data, file, err := h.courseService.DownloadFile(c.Request.Context(), fileID)
	if err != nil {
		log.Printf("DownloadFile: Service failed (fileID: %s): %v", fileID.String(), err)
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_course", "failed_to_retrieve_file")
		return
	}

	log.Printf("DownloadFile: Serving file (fileID: %s, name: %s)", file.ID.String(), file.Name)
	c.Header("Content-Disposition", "attachment; filename="+file.Name)
	c.Header("Content-Type", file.MimeType)
	c.Header("Content-Length", fmt.Sprintf("%d", file.Size))
	c.Data(http.StatusOK, file.MimeType, data)
}

func (h *CourseHandler) AddPartFiles(c *gin.Context) {
	partIDStr := c.Param("partId")
	partID, err := uuid.Parse(partIDStr)
	if err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_course", "invalid_part_id")
		return
	}

	form, _ := c.MultipartForm()
	files := form.File["files"]

	var partFiles []domain.PartFile
	for _, fileHeader := range files {
		file, err := fileHeader.Open()
		if err != nil {
			log.Printf("Failed to open file: %v", err)
			ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_course", "failed_to_process_file")
			return
		}
		defer file.Close()

		content, err := io.ReadAll(file)
		if err != nil {
			log.Printf("Failed to read file content: %v", err)
			ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_course", "failed_to_read_file_content")
			return
		}

		partFiles = append(partFiles, domain.PartFile{
			PartID:   partID,
			FileName: fileHeader.Filename,
			Content:  content,
		})
	}

	if err := h.partService.AddPartFiles(c.Request.Context(), partID, partFiles); err != nil {
		log.Printf("Failed to add part files: %v", err)
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_course", "failed_to_add_files")
		return
	}

	addedPart, err := h.partService.GetPartWithFiles(c.Request.Context(), partID)
	if err != nil {
		log.Printf("Failed to fetch updated part: %v", err)
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_course", "files_added_but_fetch_failed")
		return
	}

	addedFiles := make([]gin.H, len(addedPart.Files))
	for i, f := range addedPart.Files {
		addedFiles[i] = gin.H{
			"id":       f.ID,
			"fileName": f.FileName,
		}
	}

	c.JSON(http.StatusCreated, gin.H{
		"status": "files added",
		"files":  addedFiles,
	})
}

func (h *CourseHandler) DeletePartFile(c *gin.Context) {
	fileID, err := uuid.Parse(c.Param("fileId"))
	if err != nil {
		log.Printf("DeletePartFile: Failed to parse UUID: %s", err)
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_course", "invalid_file_id_format")
		return
	}

	if err := h.partService.DeletePartFile(c.Request.Context(), fileID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("DeletePartFile: Not deleting nonexistent file.")
			ErrorResponseTranslated(c, http.StatusNotFound, "backend_course", "file_not_found")
		} else {
			log.Printf("DeletePartFile: Failed to delete file %s", fileID)
			ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_course", "failed_to_delete_file")
		}
		return
	}

	log.Printf("DeletePartFile: Successfully deleted %s", fileID)
	c.Status(http.StatusNoContent)
}

func (h *CourseHandler) DownloadPartFile(c *gin.Context) {
	fileID, err := uuid.Parse(c.Param("fileId"))
	if err != nil {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_course", "invalid_file_id")
		return
	}

	data, file, err := h.partService.DownloadPartFile(c.Request.Context(), fileID)
	if err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_course", "file_not_found")
		return
	}

	c.Header("Content-Disposition", "attachment; filename="+file.FileName)
	c.Data(http.StatusOK, "application/octet-stream", data)
}
