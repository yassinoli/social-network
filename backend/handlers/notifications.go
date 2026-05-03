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
	GroupID       string `json:"groupId"`
	GroupName     string `json:"groupName"`
	InviterID     string `json:"inviterId"`
	InviterName   string `json:"inviterName"`
	InviterAvatar string `json:"inviterAvatar"`
	CreatedAt     string `json:"createdAt"`
}

// GroupJoinRequestNotification is for group admins: a user requested to join their group.
type GroupJoinRequestNotification struct {
	GroupID   string `json:"groupId"`
	GroupName string `json:"groupName"`
	UserID    string `json:"userId"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Avatar    string `json:"avatar"`
	CreatedAt string `json:"createdAt"`
}

// GroupNewEventNotification is for members when someone else creates an event in their group.
type GroupNewEventNotification struct {
	EventID    string `json:"eventId"`
	GroupID    string `json:"groupId"`
	GroupName  string `json:"groupName"`
	EventTitle string `json:"eventTitle"`
	EventDate  string `json:"eventDate"`
	CreatorName string `json:"creatorName"`
	CreatedAt  string `json:"createdAt"`
}

type NotificationResponse struct {
	FollowRequests        []FollowRequestNotification        `json:"followRequests"`
	GroupInvitations      []GroupInvitationNotification      `json:"groupInvitations"`
	GroupJoinRequests     []GroupJoinRequestNotification     `json:"groupJoinRequests"`
	GroupNewEvents        []GroupNewEventNotification        `json:"groupNewEvents"`
	Count                 int                                `json:"count"`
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
	groupJoinRequests := make([]GroupJoinRequestNotification, 0)
	groupNewEvents := make([]GroupNewEventNotification, 0)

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

	joinRows, err := app.DB.Query(`
		SELECT CAST(gr.group_id AS TEXT), COALESCE(g.title, ''), gr.user_id,
			COALESCE(u.first_name, ''), COALESCE(u.last_name, ''), COALESCE(u.avatar_path, ''), gr.created_at
		FROM group_requests gr
		JOIN groups g ON g.id = gr.group_id
		JOIN group_members admin_gm ON admin_gm.group_id = gr.group_id
				AND admin_gm.user_id = ? AND admin_gm.type = 'Admin'
		JOIN users u ON u.id = gr.user_id
		LEFT JOIN group_members req_member ON req_member.group_id = gr.group_id
				AND req_member.user_id = gr.user_id
		WHERE req_member.user_id IS NULL
		ORDER BY gr.created_at DESC
	`, userID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to load join request notifications"})
		return
	}
	defer joinRows.Close()

	for joinRows.Next() {
		var item GroupJoinRequestNotification
		var avatar sql.NullString
		if err := joinRows.Scan(&item.GroupID, &item.GroupName, &item.UserID, &item.FirstName, &item.LastName, &avatar, &item.CreatedAt); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to parse join request notifications"})
			return
		}
		item.Avatar = publicAssetPath(avatar)
		groupJoinRequests = append(groupJoinRequests, item)
	}
	if err := joinRows.Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to read join request notifications"})
		return
	}

	eventRows, err := app.DB.Query(`
		SELECT e.id, CAST(e.group_id AS TEXT), COALESCE(g.title, ''), COALESCE(e.title, ''), COALESCE(e.event_date, ''),
			TRIM(COALESCE(creator.first_name, '') || ' ' || COALESCE(creator.last_name, '')), e.created_at
		FROM events e
		JOIN groups g ON g.id = e.group_id
		JOIN group_members gm ON gm.group_id = e.group_id AND gm.user_id = ?
		LEFT JOIN users creator ON creator.id = e.created_by
		WHERE e.created_by IS NOT NULL AND e.created_by != ?
			AND datetime(e.created_at) > datetime('now', '-14 days')
		ORDER BY e.created_at DESC
		LIMIT 20
	`, userID, userID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to load event notifications"})
		return
	}
	defer eventRows.Close()

	for eventRows.Next() {
		var item GroupNewEventNotification
		if err := eventRows.Scan(&item.EventID, &item.GroupID, &item.GroupName, &item.EventTitle, &item.EventDate, &item.CreatorName, &item.CreatedAt); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to parse event notifications"})
			return
		}
		if item.CreatorName == "" {
			item.CreatorName = "A member"
		}
		groupNewEvents = append(groupNewEvents, item)
	}
	if err := eventRows.Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to read event notifications"})
		return
	}

	total := len(followRequests) + len(groupInvitations) + len(groupJoinRequests) + len(groupNewEvents)

	writeJSON(w, http.StatusOK, NotificationResponse{
		FollowRequests:    followRequests,
		GroupInvitations:  groupInvitations,
		GroupJoinRequests: groupJoinRequests,
		GroupNewEvents:    groupNewEvents,
		Count:             total,
	})
}
