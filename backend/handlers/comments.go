package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"social-network/helpers"
	"social-network/models/structs"

	"github.com/google/uuid"
)

func (app *App) AddCommentHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, ok := r.Context().Value(idG).(string)
	if !ok || userID == "" {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(structs.ApiError{Error: "Unauthorized"})
		return
	}

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "Method Not Allowed"})
		return
	}

	firstName, _ := r.Context().Value(firstNameG).(string)
	lastName, _ := r.Context().Value(lastNameG).(string)
	// avatarPath, _ := r.Context().Value(avatarpathG).(string)
	authorName := strings.TrimSpace(firstName + " " + lastName)

	if err := r.ParseMultipartForm(10 << 20); err != nil &&
		!strings.Contains(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to parse form"})
		return
	}

	commentText := strings.TrimSpace(r.FormValue("comment"))
	postIDStr := strings.TrimSpace(r.FormValue("postId"))

	if commentText == "" || postIDStr == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Comment and postId are required"})
		return
	}

	if len(commentText) > 200 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Comment too long (max 200 characters)"})
		return
	}

	var post structs.Post
	errPost := app.DB.QueryRow(
		`SELECT id, author_id, content, image_path, privacy, created_at FROM posts WHERE id = ?`,
		postIDStr,
	).Scan(&post.Id, &post.UserID, &post.Content, &post.ImagePath, &post.Privacy, &post.CreatedAt)
	if errPost != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Post not found"})
		return
	}

	if !app.CanSeePost(r.Context(), post) {
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(map[string]string{"error": "You cannot comment on this post"})
		return
	}

	imagePath := ""
	imageFile, fileHeader, err := r.FormFile("choose-file")
	if err != nil && err != http.ErrMissingFile {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid file upload"})
		return
	}
	if err == nil {
		defer imageFile.Close()

		if !helpers.IsAllowedImageExtension(fileHeader.Filename) {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Invalid image extension. Only jpg, jpeg, png, gif, webp allowed"})
			return
		}
		// IsRealImage expects an io.ReadSeeker — *multipart.File satisfies this
		if !helpers.IsRealImage(imageFile) {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Invalid file content. Only image files are allowed"})
			return
		}
		if fileHeader.Size > 2*1024*1024 {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Image size must be less than 2 MB"})
			return
		}

		imgName := uuid.New().String() + strings.ToLower(filepath.Ext(fileHeader.Filename))
		file, errCreate := os.Create("./static/upload/" + imgName)
		if errCreate != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "Failed to save image"})
			return
		}
		defer file.Close()

		if _, errCopy := io.Copy(file, imageFile); errCopy != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "Failed to save image"})
			return
		}
		imagePath = "/static/upload/" + imgName
	}

	id := uuid.New().String()
	_, errExec := app.DB.Exec(
		`INSERT INTO comments (id, post_id, author_id, author_name, content, image_path) VALUES (?, ?, ?, ?, ?, ?)`,
		id, postIDStr, userID, authorName, commentText, imagePath,
	)
	if errExec != nil {
		fmt.Println(errExec)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to save comment"})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Comment added successfully"})
}
