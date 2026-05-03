package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"social-network/helpers"
	models "social-network/models/structs"

	"github.com/google/uuid"
)

type ReactionCount struct {
	Type  string `json:"type"`
	Count int    `json:"count"`
}

type GroupCommentResponse struct {
	ID            string          `json:"id"`
	PostID        string          `json:"postId"`
	GroupID       string          `json:"groupId"`
	UserID        string          `json:"userId"`
	Username      string          `json:"username"`
	Content       string          `json:"content"`
	CreatedAt     string          `json:"createdAt"`
	Reactions     []ReactionCount `json:"reactions"`
	ReactionCount int             `json:"reactionCount"`
	UserReaction  string          `json:"userReaction"`
}

type GroupPostResponseWithMeta struct {
	ID            string                 `json:"id"`
	GroupID       string                 `json:"groupId"`
	UserID        string                 `json:"userId"`
	Username      string                 `json:"username"`
	Title         string                 `json:"title"`
	Content       string                 `json:"content"`
	Image         string                 `json:"image"`
	CreatedAt     string                 `json:"createdAt"`
	Reactions     []ReactionCount        `json:"reactions"`
	ReactionCount int                    `json:"reactionCount"`
	UserReaction  string                 `json:"userReaction"`
	Likes         int                    `json:"likes"`
	CommentsCount int                    `json:"commentsCount"`
	Comments      []GroupCommentResponse `json:"comments"`
}

var allowedReactionTypes = map[string]bool{
	"like":  true,
	"love":  true,
	"haha":  true,
	"wow":   true,
	"sad":   true,
	"angry": true,
}

func normalizeReactionType(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if allowedReactionTypes[value] {
		return value
	}
	return ""
}

func sortReactionCounts(counts []ReactionCount) {
	sort.Slice(counts, func(i, j int) bool {
		if counts[i].Count == counts[j].Count {
			return counts[i].Type < counts[j].Type
		}
		return counts[i].Count > counts[j].Count
	})
}

func (app *App) getGroupIDByPostID(postID string) (string, error) {
	var groupID string
	err := app.DB.QueryRow(`
		SELECT group_id
		FROM post_group
		WHERE id = ?
	`, postID).Scan(&groupID)
	return groupID, err
}

func (app *App) getGroupIDByCommentID(commentID string) (string, error) {
	var groupID string
	err := app.DB.QueryRow(`
		SELECT group_id
		FROM group_post_comments
		WHERE id = ?
	`, commentID).Scan(&groupID)
	return groupID, err
}

func (app *App) canAccessGroupByResolvedID(groupID string, userID string) error {
	group, err := app.canAccessGroupContent(groupID, userID)
	if err != nil {
		return err
	}
	if !group.IsMember {
		return errors.New("forbidden")
	}
	return nil
}

func (app *App) getReactionCounts(table string, targetColumn string, targetID string) ([]ReactionCount, int, error) {
	rows, err := app.DB.Query(`
		SELECT reaction_type, COUNT(*)
		FROM `+table+`
		WHERE `+targetColumn+` = ?
		GROUP BY reaction_type
	`, targetID)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	counts := []ReactionCount{}
	total := 0
	for rows.Next() {
		var item ReactionCount
		if err := rows.Scan(&item.Type, &item.Count); err != nil {
			return nil, 0, err
		}
		total += item.Count
		counts = append(counts, item)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	sortReactionCounts(counts)
	return counts, total, nil
}

func (app *App) getUserReaction(table string, targetColumn string, targetID string, userID string) (string, error) {
	var reaction string
	err := app.DB.QueryRow(`
		SELECT reaction_type
		FROM `+table+`
		WHERE `+targetColumn+` = ? AND user_id = ?
	`, targetID, userID).Scan(&reaction)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return normalizeReactionType(reaction), nil
}

func (app *App) getCommentsByPostID(postID string, userID string) ([]GroupCommentResponse, error) {
	rows, err := app.DB.Query(`
		SELECT c.id, c.post_id, c.group_id, c.user_id, u.first_name, c.content, c.created_at
		FROM group_post_comments c
		JOIN users u ON c.user_id = u.id
		WHERE c.post_id = ?
		ORDER BY c.created_at ASC, c.id ASC
	`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	comments := []GroupCommentResponse{}
	for rows.Next() {
		var comment GroupCommentResponse
		if err := rows.Scan(
			&comment.ID,
			&comment.PostID,
			&comment.GroupID,
			&comment.UserID,
			&comment.Username,
			&comment.Content,
			&comment.CreatedAt,
		); err != nil {
			return nil, err
		}

		comment.Reactions, comment.ReactionCount, err = app.getReactionCounts("group_comment_reactions", "comment_id", comment.ID)
		if err != nil {
			return nil, err
		}
		comment.UserReaction, err = app.getUserReaction("group_comment_reactions", "comment_id", comment.ID, userID)
		if err != nil {
			return nil, err
		}

		comments = append(comments, comment)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return comments, nil
}

func (app *App) getGroupPostWithMetaByID(postID string, userID string) (GroupPostResponseWithMeta, error) {
	var post GroupPostResponseWithMeta
	err := app.DB.QueryRow(`
		SELECT pg.id, pg.group_id, pg.user_id,  COALESCE(u.first_name, ''), pg.title, pg.content, COALESCE(pg.image, ''), pg.created_at
		FROM post_group pg
		JOIN users u ON pg.user_id = u.id
		WHERE pg.id = ?
	`, postID).Scan(
		&post.ID,
		&post.GroupID,
		&post.UserID,
		&post.Username,
		&post.Title,
		&post.Content,
		&post.Image,
		&post.CreatedAt,
	)
	if err != nil {
		return post, err
	}

	post.Reactions, post.ReactionCount, err = app.getReactionCounts("group_post_reactions", "post_id", post.ID)
	if err != nil {
		return post, err
	}
	post.UserReaction, err = app.getUserReaction("group_post_reactions", "post_id", post.ID, userID)
	if err != nil {
		return post, err
	}
	post.Comments, err = app.getCommentsByPostID(post.ID, userID)
	if err != nil {
		return post, err
	}
	post.CommentsCount = len(post.Comments)
	post.Likes = post.ReactionCount
	return post, nil
}

func (app *App) upsertReaction(table string, targetColumn string, targetID string, userID string, reactionType string) error {
	var existing string
	err := app.DB.QueryRow(`
		SELECT reaction_type
		FROM `+table+`
		WHERE `+targetColumn+` = ? AND user_id = ?
	`, targetID, userID).Scan(&existing)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	if strings.EqualFold(strings.TrimSpace(existing), reactionType) {
		_, err = app.DB.Exec(`
			DELETE FROM `+table+`
			WHERE `+targetColumn+` = ? AND user_id = ?
		`, targetID, userID)
		return err
	}

	if errors.Is(err, sql.ErrNoRows) {
		_, err = app.DB.Exec(`
			INSERT INTO `+table+` (id, `+targetColumn+`, user_id, reaction_type)
			VALUES (?, ?, ?, ?)
		`, uuid.New().String(), targetID, userID, reactionType)
		return err
	}

	_, err = app.DB.Exec(`
		UPDATE `+table+`
		SET reaction_type = ?, created_at = CURRENT_TIMESTAMP
		WHERE `+targetColumn+` = ? AND user_id = ?
	`, reactionType, targetID, userID)
	return err
}

func (app *App) GroupPostReactionHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	postID := r.PathValue("id")
	userID := r.Context().Value(idG).(string)
	groupID, err := app.getGroupIDByPostID(postID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Post not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to fetch post", http.StatusInternalServerError)
		return
	}

	if err := app.canAccessGroupByResolvedID(groupID, userID); err != nil {
		if err.Error() == "forbidden" {
			http.Error(w, "You are not allowed to react to this post", http.StatusForbidden)
			return
		}
		http.Error(w, "Failed to check group access", http.StatusInternalServerError)
		return
	}

	var req struct {
		Reaction string `json:"reaction"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	reactionType := normalizeReactionType(req.Reaction)
	if reactionType == "" {
		http.Error(w, "Invalid reaction type", http.StatusBadRequest)
		return
	}

	if err := app.upsertReaction("group_post_reactions", "post_id", postID, userID, reactionType); err != nil {
		http.Error(w, "Failed to update reaction", http.StatusInternalServerError)
		return
	}

	post, err := app.getGroupPostWithMetaByID(postID, userID)
	if err != nil {
		http.Error(w, "Failed to fetch updated post", http.StatusInternalServerError)
		return
	}

	_ = json.NewEncoder(w).Encode(post)
}

func (app *App) AddGroupPostCommentHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	postID := r.PathValue("id")
	userID := r.Context().Value(idG).(string)
	groupID, err := app.getGroupIDByPostID(postID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Post not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to fetch post", http.StatusInternalServerError)
		return
	}

	if err := app.canAccessGroupByResolvedID(groupID, userID); err != nil {
		if err.Error() == "forbidden" {
			http.Error(w, "You are not allowed to comment on this post", http.StatusForbidden)
			return
		}
		http.Error(w, "Failed to check group access", http.StatusInternalServerError)
		return
	}

	var req struct {
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	req.Content = strings.TrimSpace(req.Content)
	if req.Content == "" {
		http.Error(w, "Comment content is required", http.StatusBadRequest)
		return
	}

	commentID := uuid.New().String()
	_, err = app.DB.Exec(`
		INSERT INTO group_post_comments (id, post_id, group_id, user_id, content)
		VALUES (?, ?, ?, ?, ?)
	`, commentID, postID, groupID, userID, req.Content)
	if err != nil {
		http.Error(w, "Failed to create comment", http.StatusInternalServerError)
		return
	}

	var comment GroupCommentResponse
	err = app.DB.QueryRow(`
		SELECT c.id, c.post_id, c.group_id, c.user_id, u.first_name, c.content, c.created_at
		FROM group_post_comments c
		JOIN users u ON c.user_id = u.id
		WHERE c.id = ?
	`, commentID).Scan(
		&comment.ID,
		&comment.PostID,
		&comment.GroupID,
		&comment.UserID,
		&comment.Username,
		&comment.Content,
		&comment.CreatedAt,
	)
	if err != nil {
		http.Error(w, "Failed to fetch created comment", http.StatusInternalServerError)
		return
	}

	comment.Reactions = []ReactionCount{}
	comment.ReactionCount = 0
	comment.UserReaction = ""

	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(comment)
}

func (app *App) GroupCommentReactionHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	commentID := r.PathValue("id")
	userID := r.Context().Value(idG).(string)
	groupID, err := app.getGroupIDByCommentID(commentID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Comment not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to fetch comment", http.StatusInternalServerError)
		return
	}

	if err := app.canAccessGroupByResolvedID(groupID, userID); err != nil {
		if err.Error() == "forbidden" {
			http.Error(w, "You are not allowed to react to this comment", http.StatusForbidden)
			return
		}
		http.Error(w, "Failed to check group access", http.StatusInternalServerError)
		return
	}

	var req struct {
		Reaction string `json:"reaction"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	reactionType := normalizeReactionType(req.Reaction)
	if reactionType == "" {
		http.Error(w, "Invalid reaction type", http.StatusBadRequest)
		return
	}

	if err := app.upsertReaction("group_comment_reactions", "comment_id", commentID, userID, reactionType); err != nil {
		http.Error(w, "Failed to update reaction", http.StatusInternalServerError)
		return
	}

	rows, err := app.getCommentsByPostIDFromComment(commentID, userID)
	if err != nil {
		http.Error(w, "Failed to fetch updated comment", http.StatusInternalServerError)
		return
	}

	_ = json.NewEncoder(w).Encode(rows)
}

func (app *App) getCommentsByPostIDFromComment(commentID string, userID string) (GroupCommentResponse, error) {
	var postID string
	err := app.DB.QueryRow(`
		SELECT post_id
		FROM group_post_comments
		WHERE id = ?
	`, commentID).Scan(&postID)
	if err != nil {
		return GroupCommentResponse{}, err
	}

	comments, err := app.getCommentsByPostID(postID, userID)
	if err != nil {
		return GroupCommentResponse{}, err
	}

	for _, comment := range comments {
		if comment.ID == commentID {
			return comment, nil
		}
	}

	return GroupCommentResponse{}, sql.ErrNoRows
}

type Group struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Members     int    `json:"members"`
	Type        string `json:"type"`
}

type GroupDetail struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Members     int    `json:"members"`
	Type        string `json:"type"`
	IsMember    bool   `json:"isMember"`
	IsRequested bool   `json:"isRequested"`
	UserRole    string `json:"userRole"`
	Requesting  bool   `json:"requesting"`
}

type GroupPostResponse struct {
	ID        string `json:"id"`
	GroupID   string `json:"groupId"`
	UserID    string `json:"userId"`
	Username  string `json:"username"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Image     string `json:"image"`
	CreatedAt string `json:"createdAt"`
}

type GroupJoinRequestItem struct {
	UserID      string `json:"userId"`
	FirstName   string `json:"first_name"`
	Avatar      string `json:"avatar"`
	RequestedAt string `json:"requestedAt"`
}

type GroupInviteCandidate struct {
	UserID    string `json:"userId"`
	FirstName string `json:"first_name"`
	Avatar    string `json:"avatar"`
}

func normalizeGroupType(value string) string {
	return "public"
}

func (app *App) GroupsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		fmt.Println("Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID := r.Context().Value(idG).(string)

	myGroups, err := app.GetUserGroups(userID)
	if err != nil {
		fmt.Println("Failed to fetch your groups", http.StatusInternalServerError)
		return
	}

	allGroups, err := app.getAllGroups()
	if err != nil {
		fmt.Println("Failed to fetch groups", http.StatusInternalServerError)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string][]Group{
		"myGroups":  myGroups,
		"allGroups": allGroups,
	})
}

func (app *App) getAllGroups() ([]Group, error) {
	rows, err := app.DB.Query(`
		SELECT id, title, description, type
		FROM groups
		ORDER BY created_at DESC, id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []Group
	for rows.Next() {
		var g Group
		if err := rows.Scan(&g.ID, &g.Name, &g.Description, &g.Type); err != nil {
			return nil, err
		}

		g.Type = normalizeGroupType(g.Type)
		g.Members, err = app.countMembersGroup(g.ID)
		if err != nil {
			return nil, err
		}

		groups = append(groups, g)
	}

	if groups == nil {
		groups = []Group{}
	}

	return groups, rows.Err()
}

func (app *App) GetUserGroups(userID string) ([]Group, error) {
	rows, err := app.DB.Query(`
		SELECT g.id, g.title, g.description, g.type
		FROM groups g
		JOIN group_members gm ON g.id = gm.group_id
		WHERE gm.user_id = ?
		ORDER BY g.created_at DESC, g.id DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []Group
	for rows.Next() {
		var g Group
		if err := rows.Scan(&g.ID, &g.Name, &g.Description, &g.Type); err != nil {
			return nil, err
		}

		g.Type = normalizeGroupType(g.Type)
		g.Members, err = app.countMembersGroup(g.ID)
		if err != nil {
			return nil, err
		}

		groups = append(groups, g)
	}

	if groups == nil {
		groups = []Group{}
	}

	return groups, rows.Err()
}

func (app *App) countMembersGroup(groupID string) (int, error) {
	var count int
	err := app.DB.QueryRow(`
		SELECT COUNT(*)
		FROM group_members
		WHERE group_id = ?
	`, groupID).Scan(&count)
	return count, err
}

func (app *App) getGroupSummary(groupID string) (Group, error) {
	var group Group
	err := app.DB.QueryRow(`
		SELECT id, title, description, type
		FROM groups
		WHERE id = ?
	`, groupID).Scan(&group.ID, &group.Name, &group.Description, &group.Type)
	if err != nil {
		return group, err
	}

	group.Type = normalizeGroupType(group.Type)
	group.Members, err = app.countMembersGroup(groupID)
	return group, err
}

func (app *App) groupRequestExists(groupID string, userID string) (bool, error) {
	var exists bool
	err := app.DB.QueryRow(`
		SELECT EXISTS(
			SELECT 1
			FROM group_requests
			WHERE group_id = ? AND user_id = ?
		)
	`, groupID, userID).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func (app *App) canAccessGroupContent(groupID string, userID string) (GroupDetail, error) {
	group, err := app.getGroupSummary(groupID)
	if err != nil {
		fmt.Println("Failed to fetch group summary 10", err)
		return GroupDetail{}, err
	}

	isMember, role := app.AccessToGroup(groupID, userID)
	requesting, err := app.groupRequestExists(groupID, userID)
	if err != nil {
		fmt.Println("Failed to check group request 11", err)
		return GroupDetail{}, err
	}

	return GroupDetail{
		ID:          group.ID,
		Name:        group.Name,
		Description: group.Description,
		Members:     group.Members,
		Type:        group.Type,
		IsMember:    isMember,
		UserRole:    role,
		Requesting:  requesting,
	}, nil
}

func (app *App) CreateGroupHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		fmt.Println("Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	defer r.Body.Close()

	var payload struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Type        string `json:"type"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		fmt.Println("Invalid request body", http.StatusBadRequest)
		return
	}

	payload.Title = strings.TrimSpace(payload.Title)
	payload.Description = strings.TrimSpace(payload.Description)
	payload.Type = normalizeGroupType(payload.Type)
	if payload.Title == "" {
		fmt.Println("Title is required", http.StatusBadRequest)
		return
	}

	userID := r.Context().Value(idG).(string)
	result, err := app.DB.Exec(`
		INSERT INTO groups (title, description, creator_id, type)
		VALUES (?, ?, ?, ?)
	`, payload.Title, payload.Description, userID, payload.Type)
	if err != nil {
		fmt.Println("Cannot create group", http.StatusInternalServerError)
		return
	}

	groupID, err := result.LastInsertId()
	if err != nil {
		fmt.Println("Cannot create group", http.StatusInternalServerError)
		return
	}

	_, err = app.DB.Exec(`
		INSERT INTO group_members (group_id, user_id, type)
		VALUES (?, ?, ?)
	`, groupID, userID, "Admin")
	if err != nil {
		fmt.Println("Group created but membership setup failed", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"message": "group created",
		"groupId": groupID,
	})
}

func (app *App) GroupHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		fmt.Println("Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	groupID := r.PathValue("id")
	userID := r.Context().Value(idG).(string)

	group, err := app.canAccessGroupContent(groupID, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// 1. Set the Header first
			w.Header().Set("Content-Type", "application/json")

			// 2. Set the Status Code second
			w.WriteHeader(http.StatusNotFound)

			// 3. Write the JSON body last
			json.NewEncoder(w).Encode(map[string]string{
				"error": "The requested group does not exist",
				"code":  "GROUP_NOT_FOUND",
			})
			return
		}
		fmt.Println("Failed to fetch group", http.StatusInternalServerError, err)
		return
	}
	err = json.NewEncoder(w).Encode(group)
	if err != nil {
		fmt.Println("err")
	}
}

func (app *App) GroupJoinRequestHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		fmt.Println("Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	groupID := r.PathValue("id")
	userID := r.Context().Value(idG).(string)
	_, err := app.getGroupSummary(groupID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			fmt.Println("Group not found", http.StatusNotFound)
			return
		}
		fmt.Println("Failed to fetch group", http.StatusInternalServerError)
		return
	}
	isMember, role := app.AccessToGroup(groupID, userID)
	if isMember {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"requested": false,
			"joined":    true,
			"userRole":  role,
		})
		return
	}
	exists, err := app.groupRequestExists(groupID, userID)
	if err != nil {
		fmt.Println("Failed to update request", http.StatusInternalServerError)
		return
	}

	if exists {
		_, err = app.DB.Exec(`
			DELETE FROM group_requests
			WHERE group_id = ? AND user_id = ?
		`, groupID, userID)
		if err != nil {
			fmt.Println("Failed to cancel request", http.StatusInternalServerError)
			return
		}

		_ = json.NewEncoder(w).Encode(map[string]any{
			"requested": false,
			"joined":    false,
		})
		return
	}
	_, err = app.DB.Exec(`
		INSERT INTO group_requests (group_id, user_id)
		VALUES (?, ?)
		ON CONFLICT(group_id, user_id) DO UPDATE SET
			created_at = CURRENT_TIMESTAMP
	`, groupID, userID)
	if err != nil {
		fmt.Println("Failed to create request", http.StatusInternalServerError, err)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"requested": true,
		"joined":    false,
	})
}

func (app *App) LeaveGroupHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		fmt.Println("Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	groupID := r.PathValue("id")
	userID := r.Context().Value(idG).(string)

	isMember, _ := app.AccessToGroup(groupID, userID)
	if !isMember {
		fmt.Println("You are not a member of this group", http.StatusForbidden)
		return
	}

	_, err := app.DB.Exec(`
		DELETE FROM group_members
		WHERE group_id = ? AND user_id = ?
	`, groupID, userID)
	if err != nil {
		fmt.Println("Failed to leave group", http.StatusInternalServerError)
		return
	}

	_, _ = app.DB.Exec(`
		DELETE FROM group_requests
		WHERE group_id = ? AND user_id = ?
	`, groupID, userID)

	_ = json.NewEncoder(w).Encode(map[string]any{
		"left": true,
	})
}

func (app *App) InviteToGroupHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		fmt.Println("Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	groupID := r.PathValue("id")
	memberID := r.Context().Value(idG).(string)
	isMember, _ := app.AccessToGroup(groupID, memberID)
	if !isMember {
		fmt.Println("Only group members can invite users", http.StatusForbidden)
		return
	}

	var payload struct {
		InviteeID string `json:"inviteeId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		fmt.Println("Invalid request body", http.StatusBadRequest)
		return
	}

	payload.InviteeID = strings.TrimSpace(payload.InviteeID)
	if payload.InviteeID == "" {
		fmt.Println("inviteeId is required", http.StatusBadRequest)
		return
	}

	var exists bool
	err := app.DB.QueryRow(`
		SELECT EXISTS(SELECT 1 FROM users WHERE id = ?)
	`, payload.InviteeID).Scan(&exists)
	if err != nil {
		fmt.Println("Failed to verify user", http.StatusInternalServerError)
		return
	}
	if !exists {
		fmt.Println("User not found", http.StatusNotFound)
		return
	}

	isAlreadyMember, _ := app.AccessToGroup(groupID, payload.InviteeID)
	if isAlreadyMember {
		fmt.Println("User is already a group member", http.StatusBadRequest)
		return
	}

	_, err = app.DB.Exec(`
		INSERT INTO group_invitations (group_id, inviter_id, invitee_id, status)
		VALUES (?, ?, ?, 'pending')
		ON CONFLICT(group_id, invitee_id) DO UPDATE SET
			inviter_id = excluded.inviter_id,
			status = 'pending',
			created_at = CURRENT_TIMESTAMP
	`, groupID, memberID, payload.InviteeID)
	if err != nil {
		fmt.Println("Failed to send invitation", http.StatusInternalServerError)
		return
	}

	_ = json.NewEncoder(w).Encode(map[string]any{
		"invited":   true,
		"inviteeId": payload.InviteeID,
	})
}

func (app *App) AcceptGroupInvitationHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		fmt.Println("Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	groupID := r.PathValue("id")
	userID := r.Context().Value(idG).(string)

	_, err := app.getGroupSummary(groupID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			fmt.Println("Group not found", http.StatusNotFound)
			return
		}
		fmt.Println("Failed to fetch group", http.StatusInternalServerError)
		return
	}

	var exists bool
	err = app.DB.QueryRow(`
		SELECT EXISTS(
			SELECT 1
			FROM group_invitations
			WHERE group_id = ? AND invitee_id = ? AND status = 'pending'
		)
	`, groupID, userID).Scan(&exists)
	if err != nil {
		fmt.Println("Failed to check invitation", http.StatusInternalServerError)
		return
	}
	if !exists {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"message": "Invitation not found",
		})
		return
	}

	_, err = app.DB.Exec(`
		INSERT INTO group_members (group_id, user_id, type)
		VALUES (?, ?, 'Member')
		ON CONFLICT(group_id, user_id) DO NOTHING
	`, groupID, userID)
	if err != nil {
		fmt.Println("Failed to accept invitation", http.StatusInternalServerError)
		return
	}

	_, err = app.DB.Exec(`
		UPDATE group_invitations
		SET status = 'accepted'
		WHERE group_id = ? AND invitee_id = ? AND status = 'pending'
	`, groupID, userID)
	if err != nil {
		fmt.Println("Failed to update invitation", http.StatusInternalServerError)
		return
	}

	_, _ = app.DB.Exec(`
		DELETE FROM group_requests
		WHERE group_id = ? AND user_id = ?
	`, groupID, userID)

	writeJSON(w, http.StatusOK, map[string]any{
		"accepted": true,
		"groupId":  groupID,
	})
}

func (app *App) DeclineGroupInvitationHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		fmt.Println("Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	groupID := r.PathValue("id")
	userID := r.Context().Value(idG).(string)

	result, err := app.DB.Exec(`
		UPDATE group_invitations
		SET status = 'declined'
		WHERE group_id = ? AND invitee_id = ? AND status = 'pending'
	`, groupID, userID)
	if err != nil {
		fmt.Println("Failed to decline invitation", http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"message": "Invitation not found",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"declined": true,
		"groupId":  groupID,
	})
}

func (app *App) GetGroupJoinRequestsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		fmt.Println("Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	groupID := r.PathValue("id")
	adminID := r.Context().Value(idG).(string)
	isMember, role := app.AccessToGroup(groupID, adminID)
	if !isMember || role != "Admin" {
		fmt.Println("Only group admins can see join requests", http.StatusForbidden)
		return
	}

	rows, err := app.DB.Query(`
		SELECT gr.user_id, COALESCE(u.first_name, ''), COALESCE(u.avatar_path, ''), gr.created_at
		FROM group_requests gr
		JOIN users u ON u.id = gr.user_id
		LEFT JOIN group_members gm ON gm.group_id = gr.group_id AND gm.user_id = gr.user_id
		WHERE gr.group_id = ?
			AND gm.user_id IS NULL
		ORDER BY gr.created_at ASC
	`, groupID)
	if err != nil {
		fmt.Println("Failed to load join requests", http.StatusInternalServerError, err)
		return
	}
	defer rows.Close()

	items := []GroupJoinRequestItem{}
	for rows.Next() {
		var req GroupJoinRequestItem
		if err := rows.Scan(&req.UserID, &req.FirstName, &req.Avatar, &req.RequestedAt); err != nil {
			fmt.Println("Failed to load join requests", http.StatusInternalServerError)
			return
		}
		items = append(items, req)
	}
	if err := rows.Err(); err != nil {
		fmt.Println("Failed to load join requests", http.StatusInternalServerError)
		return
	}

	_ = json.NewEncoder(w).Encode(items)
}

func (app *App) GroupInviteCandidatesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		fmt.Println("Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	groupID := r.PathValue("id")
	memberID := r.Context().Value(idG).(string)
	isMember, _ := app.AccessToGroup(groupID, memberID)
	if !isMember {
		fmt.Println("Only group members can search invite users", http.StatusForbidden)
		return
	}

	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(query) < 2 {
		_ = json.NewEncoder(w).Encode([]GroupInviteCandidate{})
		return
	}

	needle := "%" + strings.ToLower(query) + "%"
	rows, err := app.DB.Query(`
		SELECT u.id, COALESCE(u.first_name, ''), COALESCE(u.avatar_path, '')
		FROM users u
		WHERE LOWER(COALESCE(u.first_name, '')) LIKE ?
			AND u.id NOT IN (
				SELECT gm.user_id
				FROM group_members gm
				WHERE gm.group_id = ?
			)
			AND u.id NOT IN (
				SELECT gi.invitee_id
				FROM group_invitations gi
				WHERE gi.group_id = ? AND gi.status = 'pending'
			)
		ORDER BY u.first_name ASC
		LIMIT 12
	`, needle, groupID, groupID)
	if err != nil {
		fmt.Println("Failed to search users", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	candidates := []GroupInviteCandidate{}
	for rows.Next() {
		var item GroupInviteCandidate
		if err := rows.Scan(&item.UserID, &item.FirstName, &item.Avatar); err != nil {
			fmt.Println("Failed to search users", http.StatusInternalServerError)
			return
		}
		candidates = append(candidates, item)
	}

	if err := rows.Err(); err != nil {
		fmt.Println("Failed to search users", http.StatusInternalServerError)
		return
	}

	_ = json.NewEncoder(w).Encode(candidates)
}

func (app *App) AcceptGroupJoinHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		fmt.Println("Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	fmt.Println("______________________________1_____________")

	groupID := r.PathValue("id")
	adminID := r.Context().Value(idG).(string)
	isMember, role := app.AccessToGroup(groupID, adminID)
	if !isMember || role != "Admin" {
		fmt.Println("Only group admins can accept join requests", http.StatusForbidden)
		return
	}

	var payload struct {
		UserID string `json:"userId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		fmt.Println("Invalid request body", http.StatusBadRequest)
		return
	}

	fmt.Println("______________________________2_____________")

	payload.UserID = strings.TrimSpace(payload.UserID)
	if payload.UserID == "" {
		fmt.Println("userId is required", http.StatusBadRequest)
		return
	}

	fmt.Println("______________________________3_____________")

	_, err := app.DB.Exec(`
		INSERT INTO group_members (group_id, user_id, type)
		VALUES (?, ?, 'Member')
	`, groupID, payload.UserID)
	if err != nil {
		fmt.Println("Failed to accept join request", http.StatusInternalServerError)
		return
	}

	result, err := app.DB.Exec("DELETE FROM group_requests WHERE user_id = ? AND group_id = ?", payload.UserID, groupID)
	if err != nil {
		// Log the error professionally
		fmt.Println("ERROR: failed to delete group request:", err)
		return // Or handle as needed
	}

	// Check if any row was actually deleted
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		fmt.Println("INFO: no group request found to delete")
	}

	fmt.Println("_______________final________________")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"accepted": true,
		"userId":   payload.UserID,
	})
	fmt.Println("_______________finalita________________")
}

func (app *App) DeclineGroupJoinHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		fmt.Println("Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	groupID := r.PathValue("id")
	adminID := r.Context().Value(idG).(string)
	isMember, role := app.AccessToGroup(groupID, adminID)
	if !isMember || role != "Admin" {
		fmt.Println("Only group admins can decline join requests", http.StatusForbidden)
		return
	}

	var payload struct {
		UserID string `json:"userId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		fmt.Println("Invalid request body", http.StatusBadRequest)
		return
	}

	payload.UserID = strings.TrimSpace(payload.UserID)
	if payload.UserID == "" {
		fmt.Println("userId is required", http.StatusBadRequest)
		return
	}

	result, err := app.DB.Exec("DELETE FROM group_requests WHERE user_id = ? AND group_id = ?", payload.UserID, groupID)
	if err != nil {
		// Log the error professionally
		fmt.Println("ERROR: failed to delete group request:", err)
		return // Or handle as needed
	}

	// Check if any row was actually deleted
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		fmt.Println("INFO: no group request found to delete")
	}

	_ = json.NewEncoder(w).Encode(map[string]any{
		"declined": true,
		"userId":   payload.UserID,
	})
}

func (app *App) CreatePostInGroupHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		fmt.Println("Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	groupID := r.PathValue("id")
	userID := r.Context().Value(idG).(string)
	group, err := app.canAccessGroupContent(groupID, userID)
	if err != nil {
		fmt.Println("Failed to fetch group", http.StatusInternalServerError)
		return
	}

	if group.Type == "private" && !group.IsMember {
		fmt.Println("You are not allowed to post in this group", http.StatusForbidden)
		return
	}
	if !group.IsMember {
		fmt.Println("You must be a member to post in this group", http.StatusForbidden)
		return
	}

	var req struct {
		Title   string `json:"title"`
		Content string `json:"content"`
		Image   string `json:"image"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		fmt.Println("Invalid request body", http.StatusBadRequest)
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	req.Content = strings.TrimSpace(req.Content)
	if req.Title == "" && req.Content == "" && strings.TrimSpace(req.Image) == "" {
		fmt.Println("Post content is required", http.StatusBadRequest)
		return
	}

	if err := helpers.ValidateOptionalDataURL(req.Image); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	postID := uuid.New().String()
	_, err = app.DB.Exec(`
		INSERT INTO post_group (id, group_id, user_id, title, content, image)
		VALUES (?, ?, ?, ?, ?, ?)
	`, postID, groupID, userID, req.Title, req.Content, req.Image)
	if err != nil {
		fmt.Println("Failed to create post in group", http.StatusInternalServerError)
		return
	}

	post, err := app.getGroupPostWithMetaByID(postID, userID)
	if err != nil {
		fmt.Println("Failed to fetch created post", err, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(post)
}

func (app *App) DisplayPublicGroup(w http.ResponseWriter, r *http.Request, posts []models.Post_group) []models.Post_group {
	groupID := r.PathValue("id")

	rows, err := app.DB.Query(`
		SELECT title, content, created_at
		FROM post_group
		WHERE group_id = ?
		ORDER BY created_at DESC
	`, groupID)
	if err != nil {
		fmt.Println(err, " query error")
		return nil
	}
	defer rows.Close()

	for rows.Next() {
		var post models.Post_group
		if err := rows.Scan(&post.Title, &post.Content, &post.Timed); err != nil {
			fmt.Println(err, " scanning error")
			return nil
		}
		posts = append(posts, post)
	}

	if err = rows.Err(); err != nil {
		fmt.Println(err, "rows error")
		return nil
	}

	return posts
}

func (app *App) GetPostsGroupHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		fmt.Println("Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	groupID := r.PathValue("id")
	userID := r.Context().Value(idG).(string)
	isMember := false
	var dummy int // We just need a place to put the result

	// Use QueryRow to fetch a single result
	err := app.DB.QueryRow("SELECT 1 FROM group_members WHERE group_id = ? AND user_id = ? LIMIT 1", groupID, userID).Scan(&dummy)

	if err == nil {
		isMember = true
		fmt.Println("Is member:", isMember)
	} else if err == sql.ErrNoRows {
		// This is the "normal" path if they aren't a member
		isMember = false
		fmt.Println("Not a member")
		return
	} else {
		// This is an actual database error (connection lost, syntax, etc.)
		fmt.Println("Database error:", err)
		return
	}
	rows, err := app.DB.Query(`
		SELECT pg.id
		FROM post_group pg
		WHERE pg.group_id = ?
		ORDER BY pg.created_at DESC
	`, groupID)
	if err != nil {
		fmt.Println("cant get posts", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	posts := []GroupPostResponseWithMeta{}
	for rows.Next() {
		var postID string
		if err := rows.Scan(&postID); err != nil {
			fmt.Println("error in getting posts", http.StatusInternalServerError)
			return
		}

		post, err := app.getGroupPostWithMetaByID(postID, userID)
		if err != nil {
			fmt.Println("error getting post with info", http.StatusInternalServerError)
			return
		}
		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		fmt.Println("error in scanning posts")
		return
	}
	_ = json.NewEncoder(w).Encode(posts)
}

func (app *App) GetUsersGroup(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		fmt.Println("Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	groupID := r.PathValue("id")
	userID := r.Context().Value(idG).(string)
	group, err := app.canAccessGroupContent(groupID, userID)
	if err != nil {
		fmt.Println("Failed to fetch group", http.StatusInternalServerError)
		return
	}

	if group.Type == "private" && !group.IsMember {
		fmt.Println("You are not a member of this group", http.StatusForbidden)
		return
	}

	rows, err := app.DB.Query(`
		SELECT u.id, COALESCE(u.first_name, ''), COALESCE(u.avatar_path, ''), gm.type
		FROM group_members gm
		JOIN users u ON gm.user_id = u.id
		WHERE gm.group_id = ?
		ORDER BY CASE gm.type WHEN 'Admin' THEN 0 ELSE 1 END, u.first_name
	`, groupID)
	if err != nil {
		fmt.Println("Internal server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type user struct {
		ID        string `json:"id"`
		FirstName string `json:"first_name"`
		Type      string `json:"type"`
		Avatar    string `json:"avatar"`
	}

	users := []user{}
	for rows.Next() {
		var member user
		if err := rows.Scan(&member.ID, &member.FirstName, &member.Avatar, &member.Type); err != nil {
			fmt.Println("Internal server error", http.StatusInternalServerError)
			return
		}
		users = append(users, member)
	}

	if err := rows.Err(); err != nil {
		fmt.Println("Internal server error", http.StatusInternalServerError)
		return
	}

	_ = json.NewEncoder(w).Encode(users)
}

func (app *App) AccessToGroup(groupID string, userID string) (bool, string) {
	var role string
	err := app.DB.QueryRow(`
		SELECT COALESCE(type, 'Member')
		FROM group_members
		WHERE group_id = ? AND user_id = ?
	`, groupID, userID).Scan(&role)
	if err != nil {
		return false, ""
	}

	return true, role
}
