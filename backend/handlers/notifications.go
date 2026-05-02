package handlers

import (
	"database/sql"
	"net/http"
)

type FollowRequestNotification struct {
	UserID    string `json:"userId"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Avatar    string `json:"avatar"`
	CreatedAt string `json:"createdAt"`
}

type GroupInvitationNotification struct {
	GroupID      string `json:"groupId"`
	GroupName    string `json:"groupName"`
	InviterID    string `json:"inviterId"`
	InviterName  string `json:"inviterName"`
	InviterAvatar string `json:"inviterAvatar"`
	CreatedAt    string `json:"createdAt"`
}

type NotificationResponse struct {
	FollowRequests   []FollowRequestNotification   `json:"followRequests"`
	GroupInvitations []GroupInvitationNotification `json:"groupInvitations"`
	Count            int                           `json:"count"`
}

func (app *App) NotificationsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := r.Context().Value(idG).(string)
	if !ok || userID == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Unauthorized"})
		return
	}

	followRequests := make([]FollowRequestNotification, 0)
	groupInvitations := make([]GroupInvitationNotification, 0)

	followRows, err := app.DB.Query(`
		SELECT fr.follower_id, COALESCE(u.first_name, ''), COALESCE(u.last_name, ''), COALESCE(u.avatar_path, ''), fr.created_at
		FROM follow_requests fr
		JOIN users u ON u.id = fr.follower_id
		WHERE fr.following_id = ? AND fr.status = 'pending'
		ORDER BY fr.created_at DESC
	`, userID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to load notifications"})
		return
	}
	defer followRows.Close()

	for followRows.Next() {
		var item FollowRequestNotification
		var avatar sql.NullString
		if err := followRows.Scan(&item.UserID, &item.FirstName, &item.LastName, &avatar, &item.CreatedAt); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to parse notifications"})
			return
		}
		item.Avatar = publicAssetPath(avatar)
		followRequests = append(followRequests, item)
	}
	if err := followRows.Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to read notifications"})
		return
	}

	inviteRows, err := app.DB.Query(`
		SELECT gi.group_id, COALESCE(g.title, ''), gi.inviter_id, COALESCE(u.first_name, ''), COALESCE(u.last_name, ''), COALESCE(u.avatar_path, ''), gi.created_at
		FROM group_invitations gi
		JOIN groups g ON g.id = gi.group_id
		JOIN users u ON u.id = gi.inviter_id
		WHERE gi.invitee_id = ? AND gi.status = 'pending'
		ORDER BY gi.created_at DESC
	`, userID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to load notifications"})
		return
	}
	defer inviteRows.Close()

	for inviteRows.Next() {
		var item GroupInvitationNotification
		var inviterLastName string
		var avatar sql.NullString
		if err := inviteRows.Scan(&item.GroupID, &item.GroupName, &item.InviterID, &item.InviterName, &inviterLastName, &avatar, &item.CreatedAt); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to parse notifications"})
			return
		}
		item.InviterName = item.InviterName + " " + inviterLastName
		item.InviterAvatar = publicAssetPath(avatar)
		groupInvitations = append(groupInvitations, item)
	}
	if err := inviteRows.Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to read notifications"})
		return
	}

	writeJSON(w, http.StatusOK, NotificationResponse{
		FollowRequests:   followRequests,
		GroupInvitations: groupInvitations,
		Count:            len(followRequests) + len(groupInvitations),
	})
}

func (app *App) MarkNotificationReadHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true,
	})
}
