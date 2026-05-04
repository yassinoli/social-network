package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"social-network/helpers"
	"social-network/models/structs"
)

func (app *App) GetAllUsers(r *http.Request) ([]structs.ProfileListUser, error) {
	rows, err := app.DB.Query("SELECT id, first_name, last_name, COALESCE(nickname, ''), COALESCE(avatar_path, '') FROM users WHERE id != ?", r.Context().Value(idG))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]structs.ProfileListUser, 0)
	for rows.Next() {
		var user structs.ProfileListUser
		if err := rows.Scan(&user.ID, &user.FirstName, &user.LastName, &user.Nickname, &user.AvatarPath); err != nil {
			return nil, err
		}

		user.AvatarPath = helpers.PublicAssetPath(helpers.NullableString(user.AvatarPath))
		users = append(users, user)
	}

	return users, rows.Err()
}

func (app *App) UsersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	// get all users except the requester
	users, err := app.GetAllUsers(r)
	if err != nil {
		fmt.Println("GET ALL USERS ERROR:", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Cannot get users"})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(users)
}

func (app *App) ProfileHandler(w http.ResponseWriter, r *http.Request) {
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

	viewerID := strings.TrimSpace(r.URL.Query().Get("viewer_id"))
	user, err := app.getProfileUser(targetUserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			helpers.WriteJSON(w, http.StatusNotFound, map[string]string{"message": "User not found"})
			return
		}

		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Database error"})
		return
	}

	stats, err := app.getProfileStats(targetUserID)
	if err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to load profile stats"})
		return
	}

	isMe := viewerID != "" && viewerID == targetUserID
	isFollowing, err := app.isFollowing(viewerID, targetUserID)
	if err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to resolve follow state"})
		return
	}

	followRequestPending, err := app.hasPendingFollowRequest(viewerID, targetUserID)
	if err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to resolve follow requests"})
		return
	}

	canViewRestrictedData := isMe || !user.IsPrivate || isFollowing

	response := structs.ProfileResponse{
		ID:                   user.ID,
		FirstName:            user.FirstName,
		LastName:             user.LastName,
		Email:                "",
		DateOfBirth:          "",
		AvatarPath:           helpers.PublicAssetPath(user.AvatarPath),
		Nickname:             helpers.NullStringValue(user.Nickname),
		AboutMe:              helpers.NullStringValue(user.AboutMe),
		IsPrivate:            user.IsPrivate,
		IsMe:                 isMe,
		IsFollowing:          isFollowing,
		FollowRequestPending: followRequestPending,
		CanViewPosts:         canViewRestrictedData,
		CanViewFollowers:     canViewRestrictedData,
		CanViewFollowing:     canViewRestrictedData,
		Stats:                stats,
	}

	if isMe {
		response.Email = user.Email
		response.DateOfBirth = helpers.FormatDateOnly(user.DateOfBirth)
	}

	helpers.WriteJSON(w, http.StatusOK, response)
}

func (app *App) ToggleProfilePublicHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	targetUserID := helpers.ProfilePathUserID(r)
	if targetUserID == "" {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{"message": "User ID is required"})
		return
	}

	var req struct {
		IsPrivate bool   `json:"is_private"`
		ViewerID  string `json:"viewer_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{"message": "Invalid request body"})
		return
	}

	req.ViewerID = strings.TrimSpace(req.ViewerID)
	if req.ViewerID == "" || req.ViewerID != targetUserID {
		helpers.WriteJSON(w, http.StatusForbidden, map[string]string{"message": "You can only update your own profile"})
		return
	}

	result, err := app.DB.Exec("UPDATE users SET is_private = ? WHERE id = ?", req.IsPrivate, targetUserID)
	if err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Database error"})
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to update profile privacy"})
		return
	}

	if rowsAffected == 0 {
		helpers.WriteJSON(w, http.StatusNotFound, map[string]string{"message": "User not found"})
		return
	}

	helpers.WriteJSON(w, http.StatusOK, map[string]any{
		"message":    "Profile privacy updated",
		"is_private": req.IsPrivate,
	})
}

func (app *App) GetPostsHandler(w http.ResponseWriter, r *http.Request) {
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

	viewerID := strings.TrimSpace(r.URL.Query().Get("viewer_id"))
	allowed, err := app.canViewerSeeProfile(viewerID, targetUserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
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

	query := `
		SELECT id, COALESCE(content, ''), COALESCE(image_path, ''), privacy, created_at
		FROM posts
		WHERE author_id = ?
	`
	args := []any{targetUserID}
	if viewerID != targetUserID {
		query += " AND privacy IN ('public', 'followers')"
	}
	query += " ORDER BY created_at DESC"

	rows, err := app.DB.Query(query, args...)
	if err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to load posts"})
		return
	}
	defer rows.Close()

	posts := make([]structs.ProfilePost, 0)
	for rows.Next() {
		var post structs.ProfilePost
		if err := rows.Scan(&post.ID, &post.Content, &post.ImagePath, &post.Privacy, &post.CreatedAt); err != nil {
			helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to parse posts"})
			return
		}

		post.ImagePath = helpers.PublicAssetPath(helpers.NullableString(post.ImagePath))
		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to read posts"})
		return
	}

	helpers.WriteJSON(w, http.StatusOK, posts)
}

func (app *App) getProfileConnections(w http.ResponseWriter, r *http.Request, mode string) {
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

	viewerID := strings.TrimSpace(r.URL.Query().Get("viewer_id"))
	allowed, err := app.canViewerSeeProfile(viewerID, targetUserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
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

	query := `
		SELECT u.id, u.first_name, u.last_name, COALESCE(u.nickname, ''), COALESCE(u.avatar_path, '')
		FROM followers f
		JOIN users u ON %s = u.id
		WHERE %s = ?
		ORDER BY u.first_name, u.last_name
	`

	joinColumn := "f.follower_id"
	whereColumn := "f.following_id"
	if mode == "following" {
		joinColumn = "f.following_id"
		whereColumn = "f.follower_id"
	}

	rows, err := app.DB.Query(fmt.Sprintf(query, joinColumn, whereColumn), targetUserID)
	if err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to load users"})
		return
	}
	defer rows.Close()

	users := make([]structs.ProfileListUser, 0)
	for rows.Next() {
		var user structs.ProfileListUser
		if err := rows.Scan(&user.ID, &user.FirstName, &user.LastName, &user.Nickname, &user.AvatarPath); err != nil {
			helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to parse users"})
			return
		}

		user.AvatarPath = helpers.PublicAssetPath(helpers.NullableString(user.AvatarPath))
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to read users"})
		return
	}

	helpers.WriteJSON(w, http.StatusOK, users)
}

func (app *App) getProfileUser(userID string) (structs.ProfileUser, error) {
	var user structs.ProfileUser
	err := app.DB.QueryRow(`
		SELECT id, first_name, last_name, email, date_of_birth, avatar_path, nickname, about_me, is_private
		FROM users
		WHERE id = ?
	`, userID).Scan(
		&user.ID,
		&user.FirstName,
		&user.LastName,
		&user.Email,
		&user.DateOfBirth,
		&user.AvatarPath,
		&user.Nickname,
		&user.AboutMe,
		&user.IsPrivate,
	)
	return user, err
}

func (app *App) getProfileStats(userID string) (structs.ProfileStats, error) {
	var stats structs.ProfileStats
	err := app.DB.QueryRow(`
		SELECT
			(SELECT COUNT(*) FROM posts WHERE author_id = ?),
			(SELECT COUNT(*) FROM followers WHERE following_id = ?),
			(SELECT COUNT(*) FROM followers WHERE follower_id = ?)
	`, userID, userID, userID).Scan(&stats.Posts, &stats.Followers, &stats.Following)
	return stats, err
}

func (app *App) isFollowing(viewerID, targetUserID string) (bool, error) {
	if viewerID == "" || viewerID == targetUserID {
		return false, nil
	}

	var exists int
	err := app.DB.QueryRow(`
		SELECT EXISTS(
			SELECT 1
			FROM followers
			WHERE follower_id = ? AND following_id = ?
		)
	`, viewerID, targetUserID).Scan(&exists)
	return exists == 1, err
}

func (app *App) hasPendingFollowRequest(viewerID, targetUserID string) (bool, error) {
	if viewerID == "" || viewerID == targetUserID {
		return false, nil
	}

	var exists int
	err := app.DB.QueryRow(`
		SELECT EXISTS(
			SELECT 1
			FROM follow_requests
			WHERE follower_id = ? AND following_id = ? AND status = 'pending'
		)
	`, viewerID, targetUserID).Scan(&exists)
	return exists == 1, err
}

func (app *App) canViewerSeeProfile(viewerID, targetUserID string) (bool, error) {
	user, err := app.getProfileUser(targetUserID)
	if err != nil {
		return false, err
	}

	if viewerID == targetUserID || !user.IsPrivate {
		return true, nil
	}

	return app.isFollowing(viewerID, targetUserID)
}
