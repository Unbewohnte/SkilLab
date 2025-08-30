package middleware

import (
	"Unbewohnte/SkilLab/internal/pkg/locale"

	"github.com/gin-gonic/gin"
)

func LocaleMiddleware(translator *locale.Translator) gin.HandlerFunc {
	supportedLocales := []string{
		"ru", "en", "jp", "es", "de",
	}

	return func(c *gin.Context) {
		// 1. Check URL parameter first (highest priority) - and set cookie if found
		if localeParam := c.Query("lang"); localeParam != "" {
			if err := translator.SetLocale(localeParam); err == nil {
				c.Set("locale", localeParam)
				// Set cookie to remember the preference
				c.SetCookie("locale", localeParam, 365*24*60*60, "/", "", false, true)
			}
		} else {
			// 2. Check cookie (second priority) - only if no query parameter
			if localeCookie, err := c.Cookie("locale"); err == nil && localeCookie != "" {
				if err := translator.SetLocale(localeCookie); err == nil {
					c.Set("locale", localeCookie)
				}
			} else {
				// 3. Check Accept-Language header (lowest priority)
				if acceptLang := c.GetHeader("Accept-Language"); acceptLang != "" {
					// Simple parsing - take the first supported language
					for _, supportedLocale := range supportedLocales {
						if acceptLang == supportedLocale {
							c.Set("locale", supportedLocale)
							break
						}
					}
				}
			}
		}

		// 4. Set default if no locale detected
		if _, exists := c.Get("locale"); !exists {
			defaultLocale := translator.GetLocale()
			c.Set("locale", defaultLocale)
		}

		// 5. Set translator in context for handlers to use
		c.Set("translator", translator)
		c.Next()
	}
}
