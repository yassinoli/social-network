package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"social-network/models/structs"
)

func (app *App) SendMessageHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	userID, ok := r.Context().Value(idG).(string)
	if !ok {
		SendResponceStatus(w, http.StatusInternalServerError, "server")
		fmt.Println("User not found in context")
		return
	}

	var dataSent structs.Message

	err := json.NewDecoder(r.Body).Decode(&dataSent)

	defer r.Body.Close()
	if err != nil {
		SendResponceStatus(w, http.StatusInternalServerError, "server")
		return
	}

	if dataSent.Content == "" || len(dataSent.Content) > 400 {
		SendResponceStatus(w, http.StatusBadRequest, "messagelength")
		return
	}
	switch dataSent.Type {
	case "private":
		follow, err := DoHeFollowMe(dataSent.Reciver.Id, userID, app)
		if err != nil {
			if err == sql.ErrNoRows {
				SendResponceStatus(w, http.StatusNotFound, "not found")
				return
			}

			SendResponceStatus(w, http.StatusInternalServerError, "server")
			return
		}
		if !follow {
			SendResponceStatus(w, http.StatusForbidden, "notFollowing")
			return
		}
		sendthroughWebsocket, err := InstantlySendMessageToUser(userID, dataSent.Reciver.Id, app)
		if err != nil {
			SendResponceStatus(w, http.StatusInternalServerError, "server")
			return

		}
		if !sendthroughWebsocket {
			dataSent.OnlyMe = true
		}

	case "group":
		member, err := HeIsMeember(dataSent.Reciver.Id, userID, app)
		if err != nil {
			if err == sql.ErrNoRows {
				SendResponceStatus(w, http.StatusNotFound, "not found")
				return
			}
			SendResponceStatus(w, http.StatusInternalServerError, "server")
			return
		}
		if !member {

			SendResponceStatus(w, http.StatusForbidden, "notFollowing")
			return
		}
		members, err := SelectAllMembersOfGroup(dataSent.Reciver.Id, app)
		if err != nil {
			SendResponceStatus(w, http.StatusInternalServerError, "server")
			return
		}
		dataSent.GroupRecivers = members

	default:
		SendResponceStatus(w, http.StatusBadRequest, "bad Request")
		return

	}
	createdAt := time.Now().UTC().Format(time.RFC3339Nano)

	err = addMessage(dataSent, userID, createdAt, app)
	if err != nil {
		SendResponceStatus(w, http.StatusInternalServerError, "server")
		return
	}

	dataSent.Created_at, err = time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		SendResponceStatus(w, http.StatusInternalServerError, "server")
		return
	}

	payload, err := json.Marshal(dataSent)
	if err != nil {
		SendResponceStatus(w, http.StatusInternalServerError, "server")
		return
	}

	app.Hub.Broadcast <- payload

	w.WriteHeader(http.StatusOK)
}

func (app *App) FollowersList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	userID, ok := r.Context().Value(idG).(string)
	if !ok {
		fmt.Println("User not found in context")
		return
	}
	res, err := ExtractUserFolowingAndFollowers(app, userID)
	if err != nil {
		SendResponceStatus(w, http.StatusInternalServerError, "server")
		return
	}
	keys := make([]string, 0, len(res))
	for k := range res {
		keys = append(keys, k)
	}

	rs, err := FollowersAndFollowingSortedbyLastmessagesent(app, userID, keys, res)
	if err != nil {
		log.Println("error fetching followers/following sorted by last message sent:", err)
		SendResponceStatus(w, http.StatusInternalServerError, "server")

		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(rs)
}

func (app *App) MessagesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	userID, ok := r.Context().Value(idG).(string)
	if !ok {
		SendResponceStatus(w, http.StatusInternalServerError, "server")
		fmt.Println("User not found in context")
		return
	}
	limit := 15

	followerID := r.URL.Query().Get("friend")
	before := r.URL.Query().Get("before")
	if before == "" {
		before = time.Now().UTC().Format(time.RFC3339)
	}

	follow, err := DoHeFollowMe(followerID, userID, app)
	if err != nil {
		if err == sql.ErrNoRows {
			SendResponceStatus(w, http.StatusNotFound, "not found")
			return
		}
		SendResponceStatus(w, http.StatusInternalServerError, "server")
		return
	}
	if !follow {
		SendResponceStatus(w, http.StatusForbidden, "notFollowing")
		return
	}

	res, err := fetchPrvMess(app, userID, followerID, limit, before)
	if err != nil {
		SendResponceStatus(w, http.StatusInternalServerError, "server")
		return
	}
	tmpAvatar := sql.NullString{String: "", Valid: false}
	if r.Context().Value(avatarpathG).(string) != "" {
		tmpAvatar = sql.NullString{String: r.Context().Value(avatarpathG).(string), Valid: true}
	}
	tmpUser := structs.User{
		Id:        userID,
		Firstname: r.Context().Value(firstNameG).(string),
		Lastname:  r.Context().Value(lastNameG).(string),
		Avatar:    tmpAvatar,
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.ResponseMessage{
		Messages: res,
		User:     tmpUser,
	})
}

func (app *App) GroupChatHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	userID, ok := r.Context().Value(idG).(string)
	if !ok || userID == "" {
		fmt.Println("User not found in context")
		SendResponceStatus(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	tmpAvatar := sql.NullString{String: "", Valid: false}
	if r.Context().Value(avatarpathG).(string) != "" {
		tmpAvatar = sql.NullString{String: r.Context().Value(avatarpathG).(string), Valid: true}
	}
	user := structs.User{
		Id:        userID,
		Firstname: r.Context().Value(firstNameG).(string),
		Lastname:  r.Context().Value(lastNameG).(string),
		Avatar:    tmpAvatar,
	}

	limit := 15
	idGroup := r.URL.Query().Get("id")

	before := r.URL.Query().Get("before")
	if before == "" {
		before = time.Now().UTC().Format(time.RFC3339)
	}

	member, err := HeIsMeember(idGroup, userID, app)
	if err != nil {
		if err == sql.ErrNoRows {
			SendResponceStatus(w, http.StatusNotFound, "not found")
			return
		}
		SendResponceStatus(w, http.StatusInternalServerError, "server")

		return
	}
	res := []structs.Message{}
	if !member {
		SendResponceStatus(w, http.StatusForbidden, "notFollowing")
		return
	}

	res, err = fetchGroupMessages(app, idGroup, limit, before)
	if err != nil {
		SendResponceStatus(w, http.StatusInternalServerError, "server")
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.ResponseMessage{
		Messages: res,
		User:     user,
	})
}
