package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

func (app *App) AddCommentHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID := r.Context().Value(idG)

	authorName := r.Context().Value(firstNameG).(string) + " " + r.Context().Value(lastNameG).(string)
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "Method Not Allowed"})
		return
	}

	commentText := strings.TrimSpace(r.FormValue("comment"))
	postIDStr := r.FormValue("postId")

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

	image := r.Context().Value(avatarpathG)
	id := uuid.New().String()
	query := `INSERT INTO comments (id, post_id, author_id,author_name, content, image_path) 
	        VALUES (?, ?, ?, ?, ?,?)`
	_, errExec := app.DB.Exec(query, id, postIDStr, userID, authorName, commentText, image)
	if errExec != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to save comment"})
		return
	}
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Comment added successfully",
	})
}
