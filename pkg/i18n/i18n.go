package i18n

import (
	"context"
	"encoding/json"
	"fmt"
	"go-web-app/pkg/state"
	"os"
	"path/filepath"
	"strings"
)

// Config holds the i18n configuration.
type ConfigTranslator struct {
	LocalesPath   string `yaml:"locales_path"`
	DefaultLocale string `yaml:"default_locale"`
}

// Translator holds the loaded translations.
type Translator struct {
	translations  map[string]map[string]interface{} // Change value type to interface{} for nested maps
	defaultLocale string
	context       context.Context
}

// NewTranslator initializes and returns a new Translator.
func NewTranslator(cfg ConfigTranslator) (*Translator, error) {
	t := &Translator{
		translations:  make(map[string]map[string]interface{}),
		defaultLocale: cfg.DefaultLocale,
	}

	files, err := os.ReadDir(cfg.LocalesPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read locales directory %s: %w", cfg.LocalesPath, err)
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}
		if !strings.HasSuffix(file.Name(), ".json") {
			continue
		}

		locale := strings.TrimSuffix(file.Name(), ".json")
		filePath := filepath.Join(cfg.LocalesPath, file.Name())

		data, err := os.ReadFile(filePath)
		if err != nil {
			return nil, fmt.Errorf("failed to read locale file %s: %w", filePath, err)
		}

		var translations map[string]interface{} // Use interface{} for unmarshalling nested JSON
		if err := json.Unmarshal(data, &translations); err != nil {
			return nil, fmt.Errorf("failed to unmarshal locale JSON from %s: %w", filePath, err)
		}
		t.translations[locale] = translations
	}

	if _, ok := t.translations[t.defaultLocale]; !ok {
		return nil, fmt.Errorf("default locale '%s' not found in loaded translations", t.defaultLocale)
	}

	return t, nil
}

// Translate retrieves a translated string for a given key and locale.
// It supports deep lookup using dot notation.
// Falls back to the default locale if the translation is not found in the specified locale.
// Returns a formatted string indicating the missing key if no translation is found anywhere.
func (t *Translator) Translate(key string, args ...interface{}) string {
	locale := t.defaultLocale

	if t.context != nil {
		if reqInfo := state.GetRequestInfo(t.context); reqInfo != nil && reqInfo.Language != "" {
			locale = reqInfo.Language
		}
	}

	// Try the specific locale first
	if localeTranslations, ok := t.translations[locale]; ok {
		if translated, found := findNestedValue(localeTranslations, key); found {
			return fmt.Sprintf(translated, args[1:]...)
		}
	}

	// Fallback to default locale
	if defaultTranslations, ok := t.translations[t.defaultLocale]; ok {
		if translated, found := findNestedValue(defaultTranslations, key); found {
			return fmt.Sprintf(translated, args[1:]...)
		}
	}

	// If no translation found, return the key itself
	return key
}

func (t *Translator) WithContext(ctx context.Context) *Translator {
	t.context = ctx
	return t
}

// findNestedValue recursively searches for a value in a nested map using dot notation.
// It returns the string value and a boolean indicating if it was found.
func findNestedValue(data map[string]interface{}, keyPath string) (string, bool) {
	parts := strings.Split(keyPath, ".")
	currentMap := data

	for i, part := range parts {
		value, ok := currentMap[part]
		if !ok {
			return "", false // Key part not found
		}

		if i == len(parts)-1 {
			// Last part of the key path, expect a string
			if strVal, isString := value.(string); isString {
				return strVal, true
			}
			return "", false // Not a string at the end of the path
		}

		// Not the last part, expect another map
		if nextMap, isMap := value.(map[string]interface{}); isMap {
			currentMap = nextMap
		} else {
			return "", false // Not a nested map
		}
	}
	return "", false // Should not reach here for valid paths
}
