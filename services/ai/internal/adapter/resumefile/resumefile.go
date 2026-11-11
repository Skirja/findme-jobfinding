// Package resumefile downloads resumes from the presigned URLs User hands
// over and extracts their text (FR-611).
package resumefile

import (
	"context"
	"errors"
	"net/http"
)

// Downloader implements resume.Files.
type Downloader struct {
	HTTP *http.Client
}

// Download implements resume.Files.
func (d Downloader) Download(_ context.Context, _ string, _ int64) ([]byte, error) {
	return nil, errors.New("not implemented")
}

// Extractor implements resume.Extractor.
type Extractor struct{}

// Extract implements resume.Extractor.
func (Extractor) Extract(_ string, _ []byte) (string, error) {
	return "", errors.New("not implemented")
}
