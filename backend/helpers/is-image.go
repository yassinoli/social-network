package helpers

import (
	"bytes"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"
)

// MaxPostImageBytes matches frontend home page and handlers/posts create-post limit.
const MaxPostImageBytes = 2 * 1024 * 1024

// ValidateOptionalDataURL validates an optional data-URL image (empty or whitespace-only = valid, no image).
// Expects URLs produced by browsers, e.g. data:image/png;base64,...
func ValidateOptionalDataURL(raw string) error {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}

	if !strings.HasPrefix(strings.ToLower(s), "data:") {
		return errors.New("image must be a JPEG, PNG, GIF, or WebP data URL")
	}

	payloadStart := strings.Index(s, ",")
	if payloadStart < 0 {
		return errors.New("invalid image data URL")
	}

	meta := strings.TrimSpace(strings.ToLower(s[len("data:"):payloadStart]))
	payloadEnc := strings.TrimSpace(s[payloadStart+1:])

	if meta == "" {
		return errors.New("invalid image data URL")
	}
	if idx := strings.Index(meta, ";base64"); idx < 0 {
		return errors.New("only base64-encoded data URLs are allowed")
	}
	mimePart := strings.TrimSpace(meta[:strings.Index(meta, ";base64")])
	if mimePart == "" {
		return errors.New("invalid image data URL")
	}

	if !strings.HasPrefix(mimePart, "image/") {
		return errors.New("invalid image type")
	}
	sub := strings.TrimPrefix(mimePart, "image/")
	switch sub {
	case "jpeg", "jpg", "png", "gif", "webp":
	default:
		return errors.New("invalid image extension. Only jpg, jpeg, png, gif, webp allowed")
	}

	decoded, err := base64.StdEncoding.DecodeString(payloadEnc)
	if err != nil {
		return errors.New("invalid file content. Only image files are allowed")
	}
	if len(decoded) == 0 {
		return errors.New("invalid file content. Only image files are allowed")
	}
	if len(decoded) > MaxPostImageBytes {
		return errors.New("image size must be less than 2 MB")
	}

	if !IsRealImage(bytes.NewReader(decoded)) {
		return errors.New("invalid file content. Only image files are allowed")
	}

	return nil
}

func IsAllowedImageExtension(fileName string) bool {
	ext := strings.ToLower(filepath.Ext(fileName))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp":
		return true
	default:
		return false
	}
}

// IsRealImage inspects leading bytes (magic/header) like os.Open(read) would, then rewinds.
// Caller must pass the opened upload body (e.g. multipart.File), not Filename — that is only a basename.
func IsRealImage(r io.ReadSeeker) bool {
	buffer := make([]byte, 512)
	n, err := r.Read(buffer)
	if err != nil && err != io.EOF {
		_, _ = r.Seek(0, io.SeekStart)
		return false
	}
	if n == 0 {
		_, _ = r.Seek(0, io.SeekStart)
		return false
	}
	contentType := http.DetectContentType(buffer[:n])
	ok := contentType == "image/jpeg" || contentType == "image/png" ||
		contentType == "image/gif" || contentType == "image/webp"
	if _, seekErr := r.Seek(0, io.SeekStart); seekErr != nil {
		return false
	}
	return ok
}
