package handler

import (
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
