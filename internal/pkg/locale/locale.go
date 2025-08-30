// pkg/locale/locale.go
package locale

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type Translator struct {
	locale     string
	messages   map[string]map[string]string            // section -> key -> translation
	cache      map[string]map[string]map[string]string // locale -> section -> key -> translation
	cacheMutex sync.RWMutex
	basePath   string
}

func NewTranslator(basePath, defaultLocale string) *Translator {
	t := &Translator{
		locale:   defaultLocale,
		messages: make(map[string]map[string]string),
		cache:    make(map[string]map[string]map[string]string),
		basePath: basePath,
	}

	// Preload default locale
	t.LoadLocale(defaultLocale)

	return t
}

func (t *Translator) GetLocale() string {
	return t.locale
}

func (t *Translator) LoadLocale(locale string) error {
	t.cacheMutex.Lock()
	defer t.cacheMutex.Unlock()

	// Check if already loaded in cache
	if cachedMessages, exists := t.cache[locale]; exists {
		t.messages = cachedMessages
		return nil
	}

	// Load all JSON files for this locale
	localePath := filepath.Join(t.basePath, locale)

	// Check if locale directory exists
	if _, err := os.Stat(localePath); os.IsNotExist(err) {
		return fmt.Errorf("locale directory does not exist: %s", localePath)
	}

	files, err := filepath.Glob(filepath.Join(localePath, "*.json"))
	if err != nil {
		return fmt.Errorf("failed to list locale files: %w", err)
	}

	messages := make(map[string]map[string]string)

	for _, file := range files {
		baseName := strings.TrimSuffix(filepath.Base(file), ".json")

		data, err := os.ReadFile(file)
		if err != nil {
			log.Printf("[Locale] Error reading file %s: %v", file, err)
			continue
		}

		var fileMessages map[string]string
		if err := json.Unmarshal(data, &fileMessages); err != nil {
			log.Printf("[Locale] Error parsing JSON in file %s: %v", file, err)
			continue
		}

		messages[baseName] = fileMessages
	}

	// Store in cache and set as current messages
	t.cache[locale] = messages
	t.messages = messages

	return nil
}

func (t *Translator) SetLocale(locale string) error {
	if locale == t.locale {
		return nil
	}

	if err := t.LoadLocale(locale); err != nil {
		log.Printf("[Locale] Failed to load locale %s: %v", locale, err)
		return err
	}

	t.locale = locale
	return nil
}

func (t *Translator) Translate(section, key string, args ...interface{}) string {
	t.cacheMutex.RLock()
	defer t.cacheMutex.RUnlock()

	sectionMessages, exists := t.messages[section]
	if !exists {
		return key // Return key as fallback
	}

	message, exists := sectionMessages[key]
	if !exists {
		return key // Return key as fallback
	}

	if len(args) > 0 {
		return fmt.Sprintf(message, args...)
	}

	return message
}

func (t *Translator) T(section, key string, args ...interface{}) string {
	return t.Translate(section, key, args...)
}

// GetAvailableLocales returns a list of available locales
func (t *Translator) GetAvailableLocales() ([]string, error) {
	files, err := os.ReadDir(t.basePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read locale directory: %w", err)
	}

	var locales []string
	for _, file := range files {
		if file.IsDir() {
			locales = append(locales, file.Name())
		}
	}

	return locales, nil
}

// GetSection returns all messages for a specific section
func (t *Translator) GetSection(section string) map[string]string {
	t.cacheMutex.RLock()
	defer t.cacheMutex.RUnlock()

	return t.messages[section]
}

// ReloadLocale reloads a specific locale from disk
func (t *Translator) ReloadLocale(locale string) error {
	t.cacheMutex.Lock()
	defer t.cacheMutex.Unlock()

	// Remove from cache to force reload
	delete(t.cache, locale)

	// Reload the locale
	localePath := filepath.Join(t.basePath, locale)
	files, err := filepath.Glob(filepath.Join(localePath, "*.json"))
	if err != nil {
		return fmt.Errorf("failed to list locale files: %w", err)
	}

	messages := make(map[string]map[string]string)

	for _, file := range files {
		baseName := strings.TrimSuffix(filepath.Base(file), ".json")

		data, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("failed to read %s: %w", file, err)
		}

		var fileMessages map[string]string
		if err := json.Unmarshal(data, &fileMessages); err != nil {
			return fmt.Errorf("failed to parse %s: %w", file, err)
		}

		messages[baseName] = fileMessages
	}

	t.cache[locale] = messages

	// If this is the current locale, update messages
	if t.locale == locale {
		t.messages = messages
	}

	return nil
}
