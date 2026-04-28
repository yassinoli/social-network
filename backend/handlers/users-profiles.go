package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

type profileStats struct {
	Posts     int `json:"posts"`
	Followers int `json:"followers"`
	Following int `json:"following"`
}

type profileResponse struct {
	ID                   string       `json:"id"`
	FirstName            string       `json:"first_name"`
	LastName             string       `json:"last_name"`
	Email                string       `json:"email"`
	DateOfBirth          string       `json:"date_of_birth"`
	AvatarPath           string       `json:"avatar_path"`
	Nickname             string       `json:"nickname"`
	AboutMe              string       `json:"about_me"`
	IsPrivate            bool         `json:"is_private"`
	IsMe                 bool         `json:"is_me"`
	IsFollowing          bool         `json:"is_following"`
	FollowRequestPending bool         `json:"follow_request_pending"`
	CanViewPosts         bool         `json:"can_view_posts"`
	CanViewFollowers     bool         `json:"can_view_followers"`
	CanViewFollowing     bool         `json:"can_view_following"`
	Stats                profileStats `json:"stats"`
}

type profileUser struct {
	ID          string
	FirstName   string
	LastName    string
	Email       string
	DateOfBirth string
	AvatarPath  sql.NullString
	Nickname    sql.NullString
	AboutMe     sql.NullString
	IsPrivate   bool
}

type profileListUser struct {
	ID         string `json:"id"`
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	Nickname   string `json:"nickname"`
	AvatarPath string `json:"avatar_path"`
}

type profilePost struct {
	ID        string `json:"id"`
	Content   string `json:"content"`
	ImagePath string `json:"image_path"`
	Privacy   string `json:"privacy"`
	CreatedAt string `json:"created_at"`
}

func (app *App) GetAllUsers(r *http.Request) ([]profileListUser, error) {
	rows, err := app.DB.Query("SELECT id, first_name, last_name, COALESCE(nickname, ''), COALESCE(avatar_path, '') FROM users WHERE id != ?", r.Context().Value(idG))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]profileListUser, 0)
	for rows.Next() {
		var user profileListUser
		if err := rows.Scan(&user.ID, &user.FirstName, &user.LastName, &user.Nickname, &user.AvatarPath); err != nil {
			return nil, err
		}

		user.AvatarPath = publicAssetPath(nullableString(user.AvatarPath))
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
	setProfileHeaders(w, "GET, OPTIONS")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	targetUserID := profilePathUserID(r)
	if targetUserID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "User ID is required"})
		return
	}

	viewerID := strings.TrimSpace(r.URL.Query().Get("viewer_id"))
	user, err := app.getProfileUser(targetUserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, map[string]string{"message": "User not found"})
			return
		}

		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Database error"})
		return
	}

	stats, err := app.getProfileStats(targetUserID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to load profile stats"})
		return
	}

	isMe := viewerID != "" && viewerID == targetUserID
	isFollowing, err := app.isFollowing(viewerID, targetUserID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to resolve follow state"})
		return
	}

	followRequestPending, err := app.hasPendingFollowRequest(viewerID, targetUserID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to resolve follow requests"})
		return
	}

	canViewRestrictedData := isMe || !user.IsPrivate || isFollowing

	response := profileResponse{
		ID:                   user.ID,
		FirstName:            user.FirstName,
		LastName:             user.LastName,
		Email:                "",
		DateOfBirth:          "",
		AvatarPath:           publicAssetPath(user.AvatarPath),
		Nickname:             nullStringValue(user.Nickname),
		AboutMe:              nullStringValue(user.AboutMe),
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
		response.DateOfBirth = formatDateOnly(user.DateOfBirth)
	}

	writeJSON(w, http.StatusOK, response)
}

func (app *App) ToggleProfilePublicHandler(w http.ResponseWriter, r *http.Request) {
	setProfileHeaders(w, "PUT, OPTIONS")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	targetUserID := profilePathUserID(r)
	if targetUserID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "User ID is required"})
		return
	}

	var req struct {
		IsPrivate bool   `json:"is_private"`
		ViewerID  string `json:"viewer_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Invalid request body"})
		return
	}

	req.ViewerID = strings.TrimSpace(req.ViewerID)
	if req.ViewerID == "" || req.ViewerID != targetUserID {
		writeJSON(w, http.StatusForbidden, map[string]string{"message": "You can only update your own profile"})
		return
	}

	result, err := app.DB.Exec("UPDATE users SET is_private = ? WHERE id = ?", req.IsPrivate, targetUserID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Database error"})
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to update profile privacy"})
		return
	}

	if rowsAffected == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "User not found"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message":    "Profile privacy updated",
		"is_private": req.IsPrivate,
	})
}

func (app *App) UpdateProfileHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
}

func (app *App) GetPostsHandler(w http.ResponseWriter, r *http.Request) {
	setProfileHeaders(w, "GET, OPTIONS")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	targetUserID := profilePathUserID(r)
	if targetUserID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "User ID is required"})
		return
	}

	viewerID := strings.TrimSpace(r.URL.Query().Get("viewer_id"))
	allowed, err := app.canViewerSeeProfile(viewerID, targetUserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, map[string]string{"message": "User not found"})
			return
		}

		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to resolve profile visibility"})
		return
	}

	if !allowed {
		writeJSON(w, http.StatusForbidden, map[string]string{"message": "This profile is private"})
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
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to load posts"})
		return
	}
	defer rows.Close()

	posts := make([]profilePost, 0)
	for rows.Next() {
		var post profilePost
		if err := rows.Scan(&post.ID, &post.Content, &post.ImagePath, &post.Privacy, &post.CreatedAt); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to parse posts"})
			return
		}

		post.ImagePath = publicAssetPath(nullableString(post.ImagePath))
		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to read posts"})
		return
	}

	writeJSON(w, http.StatusOK, posts)
}

func (app *App) GetFollowersHandler(w http.ResponseWriter, r *http.Request) {
	app.getProfileConnections(w, r, "followers")
}

func (app *App) GetFollowingHandler(w http.ResponseWriter, r *http.Request) {
	app.getProfileConnections(w, r, "following")
}

func (app *App) getProfileConnections(w http.ResponseWriter, r *http.Request, mode string) {
	setProfileHeaders(w, "GET, OPTIONS")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	targetUserID := profilePathUserID(r)
	if targetUserID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "User ID is required"})
		return
	}

	viewerID := strings.TrimSpace(r.URL.Query().Get("viewer_id"))
	allowed, err := app.canViewerSeeProfile(viewerID, targetUserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, map[string]string{"message": "User not found"})
			return
		}

		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to resolve profile visibility"})
		return
	}

	if !allowed {
		writeJSON(w, http.StatusForbidden, map[string]string{"message": "This profile is private"})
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
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to load users"})
		return
	}
	defer rows.Close()

	users := make([]profileListUser, 0)
	for rows.Next() {
		var user profileListUser
		if err := rows.Scan(&user.ID, &user.FirstName, &user.LastName, &user.Nickname, &user.AvatarPath); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to parse users"})
			return
		}

		user.AvatarPath = publicAssetPath(nullableString(user.AvatarPath))
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to read users"})
		return
	}

	writeJSON(w, http.StatusOK, users)
}

func setProfileHeaders(w http.ResponseWriter, methods string) {
	w.Header().Set("Content-Type", "application/json")
}

func profilePathUserID(r *http.Request) string {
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

func (app *App) getProfileUser(userID string) (profileUser, error) {
	var user profileUser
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

func (app *App) getProfileStats(userID string) (profileStats, error) {
	var stats profileStats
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

func formatDateOnly(value string) string {
	if len(value) >= 10 {
		return value[:10]
	}
	return value
}

func nullStringValue(value sql.NullString) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

func publicAssetPath(path sql.NullString) string {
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
