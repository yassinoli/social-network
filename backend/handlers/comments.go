package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (app *App) AddCommentHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID := r.Context().Value("userID")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "Method Not Allowed"})
		return
	}

	// Vérifier la session MANUELLEMENT
	// cookie, err := r.Cookie("session") // Change "session" par le nom de ton cookie si différent
	// if err != nil || cookie.Value == "" {
	// 	w.WriteHeader(http.StatusUnauthorized)
	// 	json.NewEncoder(w).Encode(map[string]string{"errofakeUserIDr": "Please login first"})
	// 	return
	// }

	// cookieValue := cookie.Value
	// userID, errSelect := database.SelectUserID("SELECT id FROM users WHERE session = ?", cookieValue)
	// if errSelect == sql.ErrNoRows {
	// 	w.WriteHeader(http.StatusUnauthorized)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Invalid session"})
	// 	return
	// } else if errSelect != nil {
	// 	w.WriteHeader(http.StatusInternalServerError)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Internal Server Error"})
	// 	return
	// }

	// if userID == 0 {
	// 	w.WriteHeader(http.StatusUnauthorized)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "User not found"})
	// 	return
	// }

	// errParse := r.ParseForm()
	// if errParse != nil {
	// 	w.WriteHeader(http.StatusBadRequest)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Invalid form data"})
	// 	return
	// }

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

	// postID, err := strconv.Atoi(postIDStr)
	// if err != nil || postID <= 0 {
	// 	w.WriteHeader(http.StatusBadRequest)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Invalid post ID"})
	// 	return
	// }
	image := ""
	id := strconv.FormatInt(time.Now().UnixNano(), 10) // fake id
	query := `INSERT INTO comments (id, post_id, author_id, content, image_path) 
	        VALUES (?, ?, ?, ?, ?)`
	creationDate := time.Now().Format("2006-01-02 15:04:05")
	_, errExec := app.DB.Exec(query, id, postIDStr, userID, commentText, image)
	if errExec != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to save comment"})
		return
	}

	// username := helpers.GetConnectUserName(w, userID)
	username := "haydar"

	// Réponse de succès
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"postId":       postIDStr,
		"comment":      commentText,
		"userName":     username,
		"creationDate": creationDate,
		"message":      "Comment added successfully",
	})
}

func (app *App) GetCommentsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	// pour la route /api/comment/{id} — à implémenter plus tard
}

func (app *App) DeleteCommentHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
}

func (app *App) LikeCommentHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
}

func (app *App) UnlikeCommentHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
}
