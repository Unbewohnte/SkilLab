package handler

import (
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
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_locale", "invalid_request")
		return
	}

	supportedLocales := map[string]bool{"en": true, "ru": true, "es": true, "ja": true, "de": true}
	if !supportedLocales[req.Locale] {
		ErrorResponseTranslated(c, http.StatusBadRequest, "backend_locale", "unsupported_locale")
		return
	}

	if err := h.translator.SetLocale(req.Locale); err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_locale", "failed_to_set_locale")
		return
	}

	c.SetCookie("locale", req.Locale, 365*24*60*60, "/", "", false, true)

	SuccessResponseTranslated(c, gin.H{"locale": req.Locale}, "backend_locale", "locale_updated")
}

func (h *LocaleHandler) GetLocales(c *gin.Context) {
	locales, err := h.translator.GetAvailableLocales()
	if err != nil {
		ErrorResponseTranslated(c, http.StatusInternalServerError, "backend_locale", "failed_to_get_locales")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"locales": locales,
		"current": h.translator.GetLocale(),
	})
}
