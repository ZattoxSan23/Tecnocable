package application

import (
	"strings"
	"tecnocable-go/backend/internal/trailer"
)

func normalizeTrailerURL(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", nil
	}
	parsed, err := trailer.Parse(raw)
	if err != nil {
		return "", err
	}
	return parsed.URL, nil
}

func normalizeTrailerPreviewURL(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", nil
	}
	return trailer.PreviewURL(raw)
}
