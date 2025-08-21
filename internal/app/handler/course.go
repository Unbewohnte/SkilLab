package handler

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/repository"
	"Unbewohnte/SkilLab/internal/service"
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
	// Get user from context
	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, domain.ErrorResponse{Message: "Unauthorized"})
		return
	}

	var req service.CreateCourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid request"})
		return
	}

	// Set creator ID from authenticated user
	req.CreatorID = user.(*domain.User).ID

	course, err := h.courseService.CreateCourse(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to create course"})
		return
	}

	c.JSON(http.StatusCreated, course)
}

func (h *CourseHandler) UpdateCourse(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("courseId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid course ID"})
		return
	}

	var req domain.UpdateCourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid request"})
		return
	}

	if err := h.courseService.UpdateCourse(c.Request.Context(), courseID, req); err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to update course"})
		return
	}

	// Return minimal success response
	c.JSON(http.StatusOK, gin.H{"status": "success"})
}

func (h *CourseHandler) DeleteCourse(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("courseId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid course ID"})
		return
	}

	_, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, domain.ErrorResponse{Message: "Unauthorized"})
		return
	}

	if err := h.courseService.DeleteCourse(c.Request.Context(), courseID); err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to delete course"})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *CourseHandler) ListCourses(c *gin.Context) {
	// Public courses
	courses, err := h.courseService.ListPublicCourses(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to list courses"})
		return
	}

	// Add user's private courses if authenticated
	if user, exists := c.Get("user"); exists {
		userCourses, err := h.courseService.ListUserCourses(c.Request.Context(), user.(*domain.User).ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to list user courses"})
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
	Title     string            `json:"title"`
	Content   string            `json:"content"`
	Order     int               `json:"order"`
	Type      string            `json:"type"`
	TestCases []TestCaseRequest `json:"testCases"`
}

func (h *CourseHandler) UpdatePart(c *gin.Context) {
	partIDStr := c.Param("partId")
	log.Printf("Received request to update part with ID: %s", partIDStr)

	partID, err := uuid.Parse(partIDStr)
	if err != nil {
		log.Printf("Invalid part ID format: %s, error: %v", partIDStr, err)
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid part ID"})
		return
	}

	var req PartUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("Failed to bind JSON request for part update: %v", err)
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	log.Printf("Successfully parsed request for part update. Title: %s, Type: %s, Order: %d, TestCasesCount: %d",
		req.Title, req.Type, req.Order, len(req.TestCases))

	// Convert to domain test cases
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

	// Update part
	if err := h.partService.UpdatePart(
		c.Request.Context(),
		partID,
		req.Title,
		req.Content,
		domain.PartType(req.Type),
		req.Order,
		testCases,
	); err != nil {
		log.Printf("Failed to update part in service: partID=%s, error=%v", partID, err)
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{
			Message: "Failed to update part: " + err.Error(),
		})
		return
	}

	log.Printf("Successfully updated part: %s", partID)

	// Fetch updated part with test cases and files
	updatedPart, err := h.partService.GetWithTestCasesAndFiles(c.Request.Context(), partID)
	if err != nil {
		log.Printf("Failed to fetch updated part after update: partID=%s, error=%v", partID, err)
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{
			Message: "Failed to get updated part",
		})
		return
	}

	log.Printf("Successfully fetched updated part with test cases and files: %s", partID)

	c.JSON(http.StatusOK, updatedPart)
}

func (h *CourseHandler) DeletePart(c *gin.Context) {
	partID, err := uuid.Parse(c.Param("partId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid part ID"})
		return
	}

	if err := h.partService.DeletePart(c.Request.Context(), partID); err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to delete part"})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *CourseHandler) AddFile(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("courseId"))
	if err != nil {
		log.Printf("AddFile: Invalid course ID format: %s", c.Param("courseId"))
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid course ID"})
		return
	}
	log.Printf("AddFile: Attempting to add file for course ID: %s", courseID.String())

	fileHeader, err := c.FormFile("file")
	if err != nil {
		log.Printf("AddFile: Failed to retrieve file from form (courseID: %s): %v", courseID.String(), err)
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "File is required or error reading file"})
		return
	}
	log.Printf("AddFile: Retrieved file header - Name: %s, Size: %d", fileHeader.Filename, fileHeader.Size)

	// Read file content
	fileData, err := fileHeader.Open()
	if err != nil {
		log.Printf("AddFile: Failed to open uploaded file (courseID: %s, filename: %s): %v", courseID.String(), fileHeader.Filename, err)
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to read file"})
		return
	}
	defer func() {
		if closeErr := fileData.Close(); closeErr != nil {
			log.Printf("AddFile: Error closing uploaded file (courseID: %s, filename: %s): %v", courseID.String(), fileHeader.Filename, closeErr) // Log close error
		}
	}()

	content, err := io.ReadAll(fileData)
	if err != nil {
		log.Printf("AddFile: Failed to read uploaded file content (courseID: %s, filename: %s): %v", courseID.String(), fileHeader.Filename, err) // Log read error
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to read file content"})
		return
	}
	log.Printf("AddFile: Successfully read file content, size: %d bytes", len(content)) // Log content size

	visibility := domain.FileVisibilityPrivate
	if c.PostForm("fileVisibility") == "public" {
		visibility = domain.FileVisibilityPublic
	}

	// Prevent creating files with no extension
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
		log.Printf("AddFile: Service failed to add file (courseID: %s, filename: %s): %v", courseID.String(), req.Name, err) // Log service error
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: fmt.Sprintf("Failed to add file: %v", err)})    // Include error detail for debugging (remove in prod if sensitive)
		return
	}

	log.Printf("AddFile: Successfully added file, ID: %s; Name: %s", addedFile.ID.String(), addedFile.Name) // Log success
	c.JSON(http.StatusCreated, addedFile)
}

func (h *CourseHandler) UpdateFile(c *gin.Context) {
	fileID, err := uuid.Parse(c.Param("fileId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid file ID"})
		return
	}

	var req domain.UpdateFileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid request"})
		return
	}

	if err := h.courseService.UpdateFile(c.Request.Context(), fileID, req); err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to update file"})
		return
	}

	c.Status(http.StatusOK)
}

func (h *CourseHandler) DeleteFile(c *gin.Context) {
	fileID, err := uuid.Parse(c.Param("fileId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid file ID"})
		return
	}

	if err := h.courseService.DeleteFile(c.Request.Context(), fileID); err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to delete file"})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *CourseHandler) DownloadFile(c *gin.Context) {
	fileID, err := uuid.Parse(c.Param("fileId"))
	if err != nil {
		log.Printf("DownloadFile: Invalid file ID format: %s", c.Param("fileId"))
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid file ID"})
		return
	}
	log.Printf("DownloadFile: Attempting to download file ID: %s", fileID.String())

	data, file, err := h.courseService.DownloadFile(c.Request.Context(), fileID)
	if err != nil {
		log.Printf("DownloadFile: Service failed (fileID: %s): %v", fileID.String(), err)
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to retrieve file"})
		return
	}

	log.Printf("DownloadFile: Serving file (fileID: %s, name: %s)", file.ID.String(), file.Name)

	// Set appropriate headers
	c.Header("Content-Disposition", "attachment; filename="+file.Name)
	c.Header("Content-Type", file.MimeType)
	c.Header("Content-Length", fmt.Sprintf("%d", file.Size))

	c.Data(http.StatusOK, file.MimeType, data)
}

func (h *CourseHandler) AddPartFiles(c *gin.Context) {
	partIDStr := c.Param("partId")
	partID, err := uuid.Parse(partIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid part ID"})
		return
	}

	// Use FormFile instead of MultipartForm
	form, _ := c.MultipartForm()
	files := form.File["files"]

	var partFiles []domain.PartFile
	for _, fileHeader := range files {
		file, err := fileHeader.Open()
		if err != nil {
			log.Printf("Failed to open file: %v", err)
			c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to process file"})
			return
		}
		defer file.Close()

		content, err := io.ReadAll(file)
		if err != nil {
			log.Printf("Failed to read file content: %v", err)
			c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to read file content"})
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
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{
			Message: "Failed to add files: " + err.Error(),
		})
		return
	}

	// Return added files with their IDs
	addedPart, err := h.partService.GetPartWithFiles(c.Request.Context(), partID)
	if err != nil {
		log.Printf("Failed to fetch updated part: %v", err)
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{
			Message: "Files added but failed to fetch details",
		})
		return
	}

	// Return the full list of files for the part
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
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{
			Message: "Invalid file ID format",
		})
		return
	}

	if err := h.partService.DeletePartFile(c.Request.Context(), fileID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("DeletePartFile: Not deleting nonexistent file.")
			c.JSON(http.StatusNotFound, domain.ErrorResponse{
				Message: "File not found",
			})
		} else {
			log.Printf("DeletePartFile: Failed to delete file %s", fileID)
			c.JSON(http.StatusInternalServerError, domain.ErrorResponse{
				Message: "Failed to delete file",
			})
		}
		return
	}

	log.Printf("DeletePartFile: Successfully deleted %s", fileID)
	c.Status(http.StatusNoContent)
}

func (h *CourseHandler) DownloadPartFile(c *gin.Context) {
	fileID, err := uuid.Parse(c.Param("fileId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid file ID"})
		return
	}

	data, file, err := h.partService.DownloadPartFile(c.Request.Context(), fileID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "File not found"})
		return
	}

	c.Header("Content-Disposition", "attachment; filename="+file.FileName)
	c.Data(http.StatusOK, "application/octet-stream", data)
}
