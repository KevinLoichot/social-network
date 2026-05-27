package api

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// imageExts is the list of accepted image extensions for uploads.
var imageExts = []string{".jpg", ".jpeg", ".png", ".gif"}

// isAllowedExt checks whether ext is in the allowed list.
func isAllowedExt(ext string, allowed []string) bool {
	for _, a := range allowed {
		if a == ext {
			return true
		}
	}
	return false
}

// saveUploadedFile reads the file from fieldName in the multipart request,
// validates its extension against allowedExt, saves it to destDir,
// and returns the relative web path (e.g. "/img/avatars/uuid.jpg").
// Returns an empty string (no error) when the field is absent (optional upload).
func saveUploadedFile(r *http.Request, fieldName, destDir string, allowedExt []string) (string, error) {
	file, header, err := r.FormFile(fieldName)
	if err == http.ErrMissingFile {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", fieldName, err)
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !isAllowedExt(ext, allowedExt) {
		return "", fmt.Errorf("file type %s not allowed", ext)
	}

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return "", fmt.Errorf("creating upload dir: %w", err)
	}

	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generating filename: %w", err)
	}
	filename := hex.EncodeToString(buf) + ext
	destPath := filepath.Join(destDir, filename)

	dst, err := os.Create(destPath)
	if err != nil {
		return "", fmt.Errorf("creating file: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		return "", fmt.Errorf("writing file: %w", err)
	}

	rel, _ := filepath.Rel("./web", destPath)
	return "/" + filepath.ToSlash(rel), nil
}
