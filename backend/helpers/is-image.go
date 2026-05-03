package helpers

import (
	"io"
	"net/http"
	"path/filepath"
	"strings"
)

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
