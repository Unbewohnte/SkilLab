package handler

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/service"
	"fmt"
	"io"
	"log"
	"net/http"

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

func (h *PartHandler) AddMedia(c *gin.Context) {
	partID, err := uuid.Parse(c.Param("partId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid part ID"})
		return
	}

	fileHeader, err := c.FormFile("media")
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Media file is required"})
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to read media file"})
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to read media content"})
		return
	}

	mimeType := http.DetectContentType(data)

	media, err := h.partService.AddMedia(c.Request.Context(), partID, fileHeader.Filename, data, mimeType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to add media"})
		return
	}

	c.JSON(http.StatusCreated, media)
}

func (h *PartHandler) GetMedia(c *gin.Context) {
	mediaID, err := uuid.Parse(c.Param("mediaId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid media ID"})
		return
	}

	media, err := h.partService.GetMedia(c.Request.Context(), mediaID)
	if err != nil {
		log.Printf("GetMedia: Failed to get %s: %s", mediaID, err)
		c.JSON(http.StatusNotFound, domain.ErrorResponse{Message: "Media not found"})
		return
	}

	c.Header("Content-Type", media.MimeType)
	c.Header("Content-Disposition", fmt.Sprintf("inline; filename=%s", media.FileName))
	c.Data(http.StatusOK, media.MimeType, media.Data)
}

func (h *PartHandler) DeleteMedia(c *gin.Context) {
	mediaID, err := uuid.Parse(c.Param("mediaId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid media ID"})
		return
	}

	if err := h.partService.DeleteMedia(c.Request.Context(), mediaID); err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to delete media"})
		return
	}

	c.Status(http.StatusNoContent)
}
