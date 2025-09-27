package handler

import (
	"Unbewohnte/SkilLab/internal/pkg/locale"

	"github.com/gin-gonic/gin"
)

// GetTranslatedMessage returns a translated message using the current request's locale
func GetTranslatedMessage(c *gin.Context, section, key string, args ...interface{}) string {
	translatorInterface, exists := c.Get("translator")
	if !exists {
		return key // fallback to key
	}

	translator := translatorInterface.(*locale.Translator)

	// The translator already has the correct locale set by your middleware
	return translator.T(section, key, args...)
}

// ErrorResponseTranslated returns a translated error response
func ErrorResponseTranslated(c *gin.Context, statusCode int, section, key string, args ...interface{}) {
	message := GetTranslatedMessage(c, section, key, args...)
	c.JSON(statusCode, gin.H{"message": message})
}

// SuccessResponseTranslated returns a translated success response
func SuccessResponseTranslated(c *gin.Context, data gin.H, section, key string, args ...interface{}) {
	if data == nil {
		data = gin.H{}
	}
	data["message"] = GetTranslatedMessage(c, section, key, args...)
	c.JSON(200, data)
}
