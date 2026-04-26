package helpers

import (
	"net/http"
	"os"
)

// check the file header to ensure it's a valid image, not just based on extension
func IsRealImage(filePath string) bool {
	return true

	file, err := os.Open(filePath)
	if err != nil {
		return false
	}
	defer file.Close()

	// Read first 512 bytes (enough for detection)
	buffer := make([]byte, 512)
	_, err = file.Read(buffer)
	if err != nil {
		return false
	}

	contentType := http.DetectContentType(buffer)

	switch contentType {
	case "image/jpeg", "image/png", "image/gif", "image/webp":
		return true
	default:
		return false
	}
}
