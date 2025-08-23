package utils

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

// MediaInfo represents media metadata for rendering
type MediaInfo struct {
	ID       string
	Type     string
	MimeType string
	FileName string
}

// Two-pass rendering: first render markdown, then process media
func RenderMarkdownWithMedia(markdown string, mediaMap map[string]MediaInfo, endpoint string) (string, error) {
	// First, render the markdown normally
	rendered, err := RenderMarkdown(markdown)
	if err != nil {
		return "", err
	}

	// Then process media references in the rendered HTML
	return processMediaReferencesInHTML(rendered, mediaMap, endpoint), nil
}

// processMediaReferencesInHTML processes media references in already-rendered HTML
func processMediaReferencesInHTML(htmlContent string, mediaMap map[string]MediaInfo, endpoint string) string {
	// Pattern to match media references in HTML: [media:{uuid}]
	re := regexp.MustCompile(`\[media:([a-f0-9-]+)\]`)

	return re.ReplaceAllStringFunc(htmlContent, func(match string) string {
		parts := re.FindStringSubmatch(match)
		if len(parts) < 2 {
			return match
		}

		mediaID := parts[1]
		media, exists := mediaMap[mediaID]
		if !exists {
			return match // Return original if media not found
		}

		// Generate appropriate HTML based on media type
		switch strings.ToLower(media.Type) {
		case "image":
			return `<img src="` + endpoint + "/" + media.ID + `" alt="` + media.FileName + `" class="img-fluid rounded mb-3" loading="lazy">`
		case "video":
			return `<div class="video-container mb-3"><video controls class="w-100 rounded"><source src="` + endpoint + "/" + media.ID + `" type="` + media.MimeType + `">Your browser does not support the video tag.</video></div>`
		case "audio":
			return `<div class="audio-container mb-3"><audio controls class="w-100"><source src="` + endpoint + "/" + media.ID + `" type="` + media.MimeType + `">Your browser does not support the audio element.</audio></div>`
		default:
			return match
		}
	})
}

// Basic markdown renderer
func RenderMarkdown(markdown string) (string, error) {
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
		),
		goldmark.WithRendererOptions(
			html.WithHardWraps(),
			html.WithXHTML(),
		),
	)

	var buf bytes.Buffer
	if err := md.Convert([]byte(markdown), &buf); err != nil {
		return "", err
	}

	return buf.String(), nil
}
