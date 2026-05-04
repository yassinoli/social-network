package helpers

import (
	"bytes"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"social-network/models/structs"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const MaxPostImageBytes = 2 * 1024 * 1024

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

func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func NewID() (string, error) {
	return uuid.NewString(), nil
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func SaveUploadedAvatar(file io.Reader, originalName string) (string, error) {
	uploadDir := "./uploads/avatars"
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		return "", err
	}

	extension := strings.ToLower(filepath.Ext(originalName))
	filenameID, err := NewID()
	if err != nil {
		return "", err
	}

	filename := filenameID + extension
	path := filepath.Join(uploadDir, filename)

	dst, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		return "", err
	}

	return path, nil
}

func NullableString(value string) sql.NullString {
	if strings.TrimSpace(value) == "" {
		return sql.NullString{}
	}

	return sql.NullString{
		String: value,
		Valid:  true,
	}
}

func MustNewID() string {
	id, _ := NewID()
	return id
}

func SortReactionCounts(counts []structs.ReactionCount) {
	sort.Slice(counts, func(i, j int) bool {
		if counts[i].Count == counts[j].Count {
			return counts[i].Type < counts[j].Type
		}
		return counts[i].Count > counts[j].Count
	})
}

func NormalizeGroupType(value string) string {
	return "public"
}

func FormatDateOnly(value string) string {
	if len(value) >= 10 {
		return value[:10]
	}
	return value
}

func NullStringValue(value sql.NullString) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

func PublicAssetPath(path sql.NullString) string {
	if !path.Valid {
		return ""
	}

	value := strings.TrimSpace(path.String)
	if value == "" {
		return ""
	}

	value = strings.TrimPrefix(value, "./")
	if !strings.HasPrefix(value, "/") {
		value = "/" + value
	}

	return value
}

func ProfilePathUserID(r *http.Request) string {
	if id := strings.TrimSpace(r.PathValue("id")); id != "" {
		return id
	}

	if id := strings.TrimSpace(r.PathValue("user_id")); id != "" {
		return id
	}

	path := strings.Trim(r.URL.Path, "/")
	parts := strings.Split(path, "/")
	if len(parts) >= 3 {
		return strings.TrimSpace(parts[2])
	}

	return ""
}
