package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"social-network/helpers"
	"social-network/models/structs"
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
	requesterID := helpers.ProfilePathUserID(r)
	if requesterID == "" {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"message": "User ID is required",
		})
		return
	}

	targetUserID := r.Context().Value(idG).(string)
	if targetUserID == "" {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Unauthorized",
		})
		return
	}

	// add to followers
	_, err := app.DB.Exec(`
		INSERT INTO followers (id, follower_id, following_id)
		VALUES (?, ?, ?)
		ON CONFLICT(follower_id, following_id) DO NOTHING
	`, helpers.MustNewID(), requesterID, targetUserID)
	if err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "Failed to accept follow request",
		})
		return
	}

	// delete follow request
	res, err := app.DB.Exec(`
		DELETE FROM follow_requests
		WHERE follower_id = ? AND following_id = ? AND status = 'pending'
	`, requesterID, targetUserID)
	if err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "Failed to clear follow request",
		})
		return
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		helpers.WriteJSON(w, http.StatusNotFound, map[string]string{
			"message": "Follow request not found",
		})
		return
	}
	user1, err := ExtractUserFolowingAndFollowers(app, requesterID)
	if err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to unfollow user"})
		return
	}
	user2, err := ExtractUserFolowingAndFollowers(app, targetUserID)
	if err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to unfollow user"})
		return
	}
	arr := []*Client{}
	arr = append(arr, &Client{
		ID:      requesterID,
		friends: user1,
	})
	arr = append(arr, &Client{
		ID:      targetUserID,
		friends: user2,
	})
	app.Hub.UpdateList <- arr

	helpers.WriteJSON(w, http.StatusOK, map[string]any{
		"message":      "Follow request accepted",
		"is_following": true,
	})
}

func (app *App) DeclineFollowRequestHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	requesterID := helpers.ProfilePathUserID(r)
	if requesterID == "" {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"message": "User ID is required",
		})
		return
	}

	targetUserID := r.Context().Value(idG).(string)
	if targetUserID == "" {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Unauthorized",
		})
		return
	}

	// delete follow request
	res, err := app.DB.Exec(`
		DELETE FROM follow_requests
		WHERE follower_id = ? AND following_id = ? AND status = 'pending'
	`, requesterID, targetUserID)
	if err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "Failed to decline follow request",
		})
		return
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		helpers.WriteJSON(w, http.StatusNotFound, map[string]string{
			"message": "Follow request not found",
		})
		return
	}

	helpers.WriteJSON(w, http.StatusOK, map[string]any{
		"message": "Follow request declined",
	})
}

func (app *App) followUser(w http.ResponseWriter, r *http.Request) {
	targetUserID := helpers.ProfilePathUserID(r)
	if targetUserID == "" {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{"message": "User ID is required"})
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
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{"message": "Viewer ID is required"})
		return
	}

	if viewerID == targetUserID {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{"message": "You cannot follow yourself"})
		return
	}

	user, err := app.getProfileUser(targetUserID)
	if err != nil {
		if err == sql.ErrNoRows {
			helpers.WriteJSON(w, http.StatusNotFound, map[string]string{"message": "User not found"})
			return
		}

		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to load target user"})
		return
	}

	if user.IsPrivate {
		_, err = app.DB.Exec(`
			INSERT INTO follow_requests (id, follower_id, following_id, status)
			VALUES (?, ?, ?, 'pending')
			ON CONFLICT(follower_id, following_id)
			DO UPDATE SET status = 'pending', created_at = CURRENT_TIMESTAMP
		`, helpers.MustNewID(), viewerID, targetUserID)
		if err != nil {
			helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to create follow request"})
			return
		}

		helpers.WriteJSON(w, http.StatusOK, map[string]any{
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
	`, helpers.MustNewID(), viewerID, targetUserID)
	if err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to follow user"})
		return
	}

	_, _ = app.DB.Exec(`
		DELETE FROM follow_requests
		WHERE follower_id = ? AND following_id = ?
	`, viewerID, targetUserID)

	user1, err := ExtractUserFolowingAndFollowers(app, viewerID)
	if err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to unfollow user"})
		return
	}
	user2, err := ExtractUserFolowingAndFollowers(app, targetUserID)
	if err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to unfollow user"})
		return
	}
	arr := []*Client{}
	arr = append(arr, &Client{
		ID:      viewerID,
		friends: user1,
	})
	arr = append(arr, &Client{
		ID:      targetUserID,
		friends: user2,
	})
	app.Hub.UpdateList <- arr
	helpers.WriteJSON(w, http.StatusOK, map[string]any{
		"message":                "Now following user",
		"is_following":           true,
		"follow_request_pending": false,
	})
}

func (app *App) unfollowUser(w http.ResponseWriter, r *http.Request) {
	targetUserID := helpers.ProfilePathUserID(r)
	if targetUserID == "" {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{"message": "User ID is required"})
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
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{"message": "Viewer ID is required"})
		return
	}

	_, err := app.DB.Exec(`
		DELETE FROM followers
		WHERE follower_id = ? AND following_id = ?
	`, viewerID, targetUserID)
	if err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to unfollow user"})
		return
	}

	_, err = app.DB.Exec(`
		DELETE FROM follow_requests
		WHERE follower_id = ? AND following_id = ?
	`, viewerID, targetUserID)
	if err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to clear follow request"})
		return
	}

	helpers.WriteJSON(w, http.StatusOK, map[string]any{
		"message":                "Follow removed",
		"is_following":           false,
		"follow_request_pending": false,
	})
}

func (app *App) ProfileFollowersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	targetUserID := helpers.ProfilePathUserID(r)
	if targetUserID == "" {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{"message": "User ID is required"})
		return
	}

	viewerID, _ := r.Context().Value(idG).(string)
	if viewerID == "" {
		viewerID = strings.TrimSpace(r.URL.Query().Get("viewer_id"))
	}

	allowed, err := app.canViewerSeeProfile(viewerID, targetUserID)
	if err != nil {
		if err == sql.ErrNoRows {
			helpers.WriteJSON(w, http.StatusNotFound, map[string]string{"message": "User not found"})
			return
		}
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to resolve profile visibility"})
		return
	}
	if !allowed {
		helpers.WriteJSON(w, http.StatusForbidden, map[string]string{"message": "This profile is private"})
		return
	}

	rows, err := app.DB.Query(`
		SELECT u.id, u.first_name, u.last_name, COALESCE(u.nickname, ''), COALESCE(u.avatar_path, '')
		FROM followers f
		JOIN users u ON u.id = f.follower_id
		WHERE f.following_id = ?
		ORDER BY f.created_at DESC
	`, targetUserID)
	if err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to load followers"})
		return
	}
	defer rows.Close()

	followers := make([]structs.ProfileListUser, 0)
	for rows.Next() {
		var user structs.ProfileListUser
		if err := rows.Scan(&user.ID, &user.FirstName, &user.LastName, &user.Nickname, &user.AvatarPath); err != nil {
			helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to parse followers"})
			return
		}
		user.AvatarPath = helpers.PublicAssetPath(helpers.NullableString(user.AvatarPath))
		followers = append(followers, user)
	}
	if err := rows.Err(); err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to read followers"})
		return
	}

	helpers.WriteJSON(w, http.StatusOK, followers)
}

func (app *App) ProfileFollowingHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	targetUserID := helpers.ProfilePathUserID(r)
	if targetUserID == "" {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{"message": "User ID is required"})
		return
	}

	viewerID, _ := r.Context().Value(idG).(string)
	if viewerID == "" {
		viewerID = strings.TrimSpace(r.URL.Query().Get("viewer_id"))
	}

	allowed, err := app.canViewerSeeProfile(viewerID, targetUserID)
	if err != nil {
		if err == sql.ErrNoRows {
			helpers.WriteJSON(w, http.StatusNotFound, map[string]string{"message": "User not found"})
			return
		}
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to resolve profile visibility"})
		return
	}
	if !allowed {
		helpers.WriteJSON(w, http.StatusForbidden, map[string]string{"message": "This profile is private"})
		return
	}

	rows, err := app.DB.Query(`
		SELECT u.id, u.first_name, u.last_name, COALESCE(u.nickname, ''), COALESCE(u.avatar_path, '')
		FROM followers f
		JOIN users u ON u.id = f.following_id
		WHERE f.follower_id = ?
		ORDER BY f.created_at DESC
	`, targetUserID)
	if err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to load following list"})
		return
	}
	defer rows.Close()

	following := make([]structs.ProfileListUser, 0)
	for rows.Next() {
		var user structs.ProfileListUser
		if err := rows.Scan(&user.ID, &user.FirstName, &user.LastName, &user.Nickname, &user.AvatarPath); err != nil {
			helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to parse following list"})
			return
		}
		user.AvatarPath = helpers.PublicAssetPath(helpers.NullableString(user.AvatarPath))
		following = append(following, user)
	}
	if err := rows.Err(); err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to read following list"})
		return
	}

	helpers.WriteJSON(w, http.StatusOK, following)
}
