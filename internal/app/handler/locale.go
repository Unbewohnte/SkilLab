package handler

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/pkg/locale"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LocaleHandler struct {
	translator *locale.Translator
}

func NewLocaleHandler(translator *locale.Translator) *LocaleHandler {
	return &LocaleHandler{translator: translator}
}

func (h *LocaleHandler) SetLocale(c *gin.Context) {
	var req struct {
		Locale string `json:"locale"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid request"})
		return
	}

	// Validate locale is supported
	supportedLocales := map[string]bool{"en": true, "ru": true}
	if !supportedLocales[req.Locale] {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Unsupported locale"})
		return
	}

	// Set locale in translator
	if err := h.translator.SetLocale(req.Locale); err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to set locale"})
		return
	}

	// Set cookie for future requests
	c.SetCookie("locale", req.Locale, 365*24*60*60, "/", "", false, true)

	c.JSON(http.StatusOK, gin.H{
		"message": "Locale updated successfully",
		"locale":  req.Locale,
	})
}

func (h *LocaleHandler) GetLocales(c *gin.Context) {
	locales, err := h.translator.GetAvailableLocales()
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to get available locales"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"locales": locales,
		"current": h.translator.GetLocale(),
	})
}
