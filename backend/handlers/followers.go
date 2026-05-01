package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
)

func (app *App) FollowRequestHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	switch r.Method {
	case http.MethodPost:
		app.followUser(w, r)
	case http.MethodDelete:
		app.unfollowUser(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (app *App) UnfollowHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	app.unfollowUser(w, r)
}

func (app *App) AcceptFollowRequestHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	targetUserID := profilePathUserID(r)
	if targetUserID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "User ID is required",
		})
		return
	}

	var req struct {
		ViewerID string `json:"viewer_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Invalid request body",
		})
		return
	}

	viewerID := r.Context().Value(idG).(string)
	if viewerID == "" {
		viewerID = strings.TrimSpace(r.URL.Query().Get("viewer_id"))
	}

	if viewerID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Viewer ID is required",
		})
		return
	}

	// add to followers
	_, err := app.DB.Exec(`
		INSERT INTO followers (id, follower_id, following_id)
		VALUES (?, ?, ?)
		ON CONFLICT(follower_id, following_id) DO NOTHING
	`, mustNewID(), viewerID, targetUserID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "Failed to accept follow request",
		})
		return
	}

	// delete follow request
	res, err := app.DB.Exec(`
		DELETE FROM follow_requests
		WHERE follower_id = ? AND following_id = ? AND status = 'pending'
	`, viewerID, targetUserID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "Failed to clear follow request",
		})
		return
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"message": "Follow request not found",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message":      "Follow request accepted",
		"is_following": true,
	})
}

func (app *App) DeclineFollowRequestHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	targetUserID := profilePathUserID(r)
	if targetUserID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "User ID is required",
		})
		return
	}

	var req struct {
		ViewerID string `json:"viewer_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Invalid request body",
		})
		return
	}

	viewerID := r.Context().Value(idG).(string)
	if viewerID == "" {
		viewerID = strings.TrimSpace(r.URL.Query().Get("viewer_id"))
	}

	if viewerID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Viewer ID is required",
		})
		return
	}

	// delete follow request
	res, err := app.DB.Exec(`
		DELETE FROM follow_requests
		WHERE follower_id = ? AND following_id = ? AND status = 'pending'
	`, viewerID, targetUserID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "Failed to decline follow request",
		})
		return
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"message": "Follow request not found",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "Follow request declined",
	})
}

func (app *App) followUser(w http.ResponseWriter, r *http.Request) {
	targetUserID := profilePathUserID(r)
	if targetUserID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "User ID is required"})
		return
	}

	var req struct {
		ViewerID string `json:"viewer_id"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	viewerID := r.Context().Value(idG).(string)
	if viewerID == "" {
		viewerID = strings.TrimSpace(r.URL.Query().Get("viewer_id"))
	}

	if viewerID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Viewer ID is required"})
		return
	}

	if viewerID == targetUserID {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "You cannot follow yourself"})
		return
	}

	user, err := app.getProfileUser(targetUserID)
	if err != nil {
		if err == sql.ErrNoRows {
			writeJSON(w, http.StatusNotFound, map[string]string{"message": "User not found"})
			return
		}

		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to load target user"})
		return
	}

	if user.IsPrivate {
		_, err = app.DB.Exec(`
			INSERT INTO follow_requests (id, follower_id, following_id, status)
			VALUES (?, ?, ?, 'pending')
			ON CONFLICT(follower_id, following_id)
			DO UPDATE SET status = 'pending', created_at = CURRENT_TIMESTAMP
		`, mustNewID(), viewerID, targetUserID)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to create follow request"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"message":                "Follow request sent",
			"is_following":           false,
			"follow_request_pending": true,
		})
		return
	}

	_, err = app.DB.Exec(`
		INSERT INTO followers (id, follower_id, following_id)
		VALUES (?, ?, ?)
		ON CONFLICT(follower_id, following_id) DO NOTHING
	`, mustNewID(), viewerID, targetUserID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to follow user"})
		return
	}

	_, _ = app.DB.Exec(`
		DELETE FROM follow_requests
		WHERE follower_id = ? AND following_id = ?
	`, viewerID, targetUserID)

	writeJSON(w, http.StatusOK, map[string]any{
		"message":                "Now following user",
		"is_following":           true,
		"follow_request_pending": false,
	})
}

func (app *App) unfollowUser(w http.ResponseWriter, r *http.Request) {
	targetUserID := profilePathUserID(r)
	if targetUserID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "User ID is required"})
		return
	}

	var req struct {
		ViewerID string `json:"viewer_id"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	viewerID := r.Context().Value(idG).(string)
	if viewerID == "" {
		viewerID = strings.TrimSpace(r.URL.Query().Get("viewer_id"))
	}

	if viewerID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Viewer ID is required"})
		return
	}

	_, err := app.DB.Exec(`
		DELETE FROM followers
		WHERE follower_id = ? AND following_id = ?
	`, viewerID, targetUserID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to unfollow user"})
		return
	}

	_, err = app.DB.Exec(`
		DELETE FROM follow_requests
		WHERE follower_id = ? AND following_id = ?
	`, viewerID, targetUserID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to clear follow request"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message":                "Follow removed",
		"is_following":           false,
		"follow_request_pending": false,
	})
}

func mustNewID() string {
	id, _ := newID()
	return id
}
