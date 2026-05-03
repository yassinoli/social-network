package handlers

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"time"

	"social-network/models/structs"

	"github.com/google/uuid"
)

type Tstruct struct {
	id              string
	TimeLastmessage time.Time
}

func ExtractUserFolowingAndFollowers(app *App, userId string) (map[string]*structs.User, error) {
	users := make(map[string]*structs.User, 0)

	followingRow, err := app.DB.Query(`
    SELECT u.id, COALESCE(u.nickname, ''), COALESCE(u.avatar_path, ''), u.first_name, u.last_name
    FROM users u
    JOIN followers f 
      ON u.id = f.following_id
    WHERE f.follower_id = ?`, userId)
	if err != nil {
		if err != sql.ErrNoRows {
			return users, err
		}
	}
	defer followingRow.Close()

	for followingRow.Next() {
		user := &structs.User{}

		if err = followingRow.Scan(&user.Id, &user.Username, &user.Avatar, &user.Firstname, &user.Lastname); err != nil {
			return nil, err
		}
		users[user.Id] = user
	}

	followersgRow, err := app.DB.Query(`
       SELECT u.id,
       COALESCE(u.nickname, ''),
       COALESCE(u.avatar_path, ''),
	    u.first_name,
		u.last_name
       FROM users u
       JOIN followers f ON u.id = f.follower_id
       WHERE f.following_id = ?
        `, userId)
	if err != nil {
		if err != sql.ErrNoRows {
			return users, err
		}
	}
	defer followersgRow.Close()
	for followersgRow.Next() {
		user := &structs.User{}
		if err = followersgRow.Scan(&user.Id, &user.Username, &user.Avatar, &user.Firstname, &user.Lastname); err != nil {
			return nil, err
		}
		users[user.Id] = user
	}

	return users, nil
}

func FollowersAndFollowingSortedbyLastmessagesent(app *App, userId any, ids []string, users map[string]*structs.User) ([]*structs.User, error) {
	var fill []Tstruct
	var res []*structs.User
	for _, id := range ids {

		var t time.Time

		t, err := ExtractTimeOFLastmessage(app, userId, id)
		if err != nil {
			if err == sql.ErrNoRows {
				return res, nil
			}
			return res, err
		}

		v := Tstruct{
			id:              id,
			TimeLastmessage: t,
		}
		fill = append(fill, v)

	}

	SortByRecent(fill)
	for _, ob := range fill {
		// TODO need To add if user is enligne or not
		copy := users[ob.id]
		copy.TimeOfLastMessg = ob.TimeLastmessage
		lastMessage, err := ExtractLastMessagePreview(app, userId, ob.id)
		if err != nil {
			return res, err
		}
		copy.LastMessage = lastMessage
		res = append(res, copy)
	}
	h := app.Hub.Clients
	for _, user := range res {
		for client := range h {
			if user.Id == client.ID {
				user.LoggedIn = true
			}
		}
	}

	return res, nil
}

func GetchatThreadID(app *App, userId1 string, userId2 any) (string, error) {
	var chatThread string
	err := app.DB.QueryRow(`
	SELECT id
    FROM chat_threads
    WHERE (participant1_id = ? AND participant2_id = ?)
    OR (participant1_id = ? AND participant2_id = ?)
	
	`, userId1, userId2, userId2, userId1).Scan(&chatThread)
	if err != nil {
		if err != sql.ErrNoRows {
			return chatThread, err
		}
	}
	return chatThread, nil
}

func ExtractTimeOFLastmessage(app *App, UserID any, Followerid string) (time.Time, error) {
	var timeOfLastMessageDB sql.NullString
	var timeOfLastMessage time.Time
	if err := app.DB.QueryRow(`
  SELECT Max(created_at) 
  FROM messages 
  WHERE  type = 'private'
  AND (
        (reciever_id = ? AND sender_id = ?)
     OR (reciever_id = ? AND sender_id = ?)
  )
`, UserID, Followerid, Followerid, UserID).Scan(&timeOfLastMessageDB); err != nil {
		if err != sql.ErrNoRows {
			return timeOfLastMessage, err
		}
	}
	if timeOfLastMessageDB.Valid {
		parsedTime, err := time.Parse(time.RFC3339Nano, timeOfLastMessageDB.String)
		if err != nil {
			return timeOfLastMessage, err
		}
		timeOfLastMessage = parsedTime
	}

	return timeOfLastMessage, nil
}

func ExtractLastMessagePreview(app *App, userID any, followerID string) (string, error) {
	var content sql.NullString
	err := app.DB.QueryRow(`
	SELECT content
	FROM messages
	WHERE type = 'private'
	  AND (
	        (reciever_id = ? AND sender_id = ?)
	     OR (reciever_id = ? AND sender_id = ?)
	  )
	ORDER BY created_at DESC
	LIMIT 1
	`, userID, followerID, followerID, userID).Scan(&content)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", nil
		}
		return "", err
	}

	if content.Valid {
		return content.String, nil
	}

	return "", nil
}

func SortByRecent(fill []Tstruct) {
	sort.Slice(fill, func(i, j int) bool {
		return fill[i].TimeLastmessage.After(fill[j].TimeLastmessage)
	})
}

func DoHeFollowMe(follower_id string, userId any, app *App) (bool, error) {
	var exists bool
	err := app.DB.QueryRow(`
		SELECT EXISTS (
			SELECT 1
			FROM users
			WHERE id = ?
		)
	`, follower_id).Scan(&exists)
	if err != nil {
		log.Println("DB error:", err)

		return false, err
	}
	if !exists {
		return false, sql.ErrNoRows
	}

	err = app.DB.QueryRow(`
		SELECT EXISTS (
			SELECT 1
			FROM followers
			WHERE (follower_id = ? AND following_id = ?)
			   OR (follower_id = ? AND following_id = ?)
		)
	`, follower_id, userId, userId, follower_id).Scan(&exists)
	if err != nil {
		log.Println("DB error:", err)

		return false, err
	}

	return exists, nil
}

func CreatThread(follower_id string, userId any, app *App) error {
	id := GenerateHashedID()
	_, err := app.DB.Exec(`INSERT INTO chat_threads (id, participant1_id, participant2_id)
		VALUES (?, ?, ?)`, id, follower_id, userId)
	return err
}

func GenerateHashedID() string {
	// generate UUID
	id := uuid.New().String()
	// hash it
	hash := sha256.Sum256([]byte(id))
	return hex.EncodeToString(hash[:])
}

func HeIsMeember(idGroup string, userId any, app *App) (bool, error) {
	var exists bool
	err := app.DB.QueryRow(`
		SELECT EXISTS (
			SELECT 1
			FROM groups
			WHERE id = ?
		)
	`, idGroup).Scan(&exists)
	if err != nil {
		log.Println("DB error:", err)

		return false, err
	}
	if !exists {
		return false, sql.ErrNoRows
	}
	err = app.DB.QueryRow(`
		SELECT EXISTS (
			SELECT 1
			FROM group_members
			WHERE group_id = ? AND user_id = ?
			  
		)
	`, idGroup, userId).Scan(&exists)
	if err != nil {
		log.Println("DB error:", err)

		return false, err
	}

	return exists, nil
}

func addMessage(Message structs.Message, senderID string, createdAt string, app *App) error {
	id := GenerateHashedID()
	fmt.Println("Adding message with ID:", senderID)
	// When inserting a message
	_, err := app.DB.Exec(
		"INSERT INTO messages (id, reciever_id, sender_id, type, content,created_at) VALUES (?, ?, ?, ?, ?, ?)",
		id,
		Message.Reciver.Id,
		senderID,
		Message.Type,
		Message.Content,
		createdAt,
	)
	if err != nil {
		log.Println("insert error:", err)
		return err
	}
	return nil
}

func SelectAllMembersOfGroup(group_id string, app *App) (map[string]structs.User, error) {
	res := make(map[string]structs.User)
	Rows, err := app.DB.Query(`SELECT  user_id
	 FROM group_members 
	WHERE group_id = ?
	 `, group_id)
	if err != nil {
		return res, err
	}
	for Rows.Next() {
		var user structs.User
		if err := Rows.Scan(&user.Id); err != nil {
			return res, err
		}
		res[user.Id] = user
	}
	return res, nil
}

func SendResponceStatus(w http.ResponseWriter, status int, mess string) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(structs.ApiError{
		Error: mess,
	})
}

func InstantlySendMessageToUser(user_id, reciverid string, app *App) (bool, error) {
	var exists bool
	err := app.DB.QueryRow(`
        SELECT EXISTS (
            SELECT 1 FROM users
            WHERE id = ?
            AND (
                is_private = false
                OR EXISTS (
                    SELECT 1 FROM followers
                    WHERE follower_id = ? AND following_id = ?
                )
            )
        )
    `, reciverid, reciverid, user_id).Scan(&exists)
	if err != nil {
		log.Println("DB error:", err)
		return false, err
	}
	return exists, nil
}

func fetchPrvMess(app *App, userID any, followerID string, limit int, before string) ([]structs.Message, error) {
	rows, err := app.DB.Query(`
     SELECT id, content, sender_id, created_at, avatar_path, first_name,  last_name
FROM (
    SELECT 
	    m.id,
        m.content, 
        m.sender_id, 
        m.created_at, 
        u.avatar_path,
		u.first_name,
		u.last_name
    FROM messages m
    JOIN users u ON u.id = m.sender_id
    WHERE m.type = 'private'
	AND m.created_at < ?
      AND (
        (m.sender_id = ? AND m.reciever_id = ?)
        OR (m.sender_id = ? AND m.reciever_id = ?)
      )
    ORDER BY m.created_at DESC
    LIMIT ? 
) AS paged
ORDER BY created_at ASC
    `, before, userID, followerID, followerID, userID, limit)
	if err != nil {
		log.Println("DB error in fetch messages:", err)
		return nil, err
	}
	defer rows.Close()

	res := []structs.Message{}
	for rows.Next() {
		var message structs.Message
		err := rows.Scan(&message.Id, &message.Content, &message.Sender.Id, &message.Created_at, &message.Sender.Avatar, &message.Sender.Firstname, &message.Sender.Lastname)
		if err != nil {
			log.Println("DB error:", err)
			return nil, err
		}

		res = append(res, message)
	}
	return res, err
}

func fetchGroupMessages(app *App, idGroup string, limit int, before string) ([]structs.Message, error) {
	rows, err := app.DB.Query(`SELECT id,content, sender_id, created_at, avatar_path, first_name,  last_name
FROM (
    SELECT 
	    m.id,
        m.content, 
        m.sender_id, 
        m.created_at, 
        u.avatar_path,
		u.first_name,
		u.last_name
    FROM messages m
    JOIN users u ON u.id = m.sender_id
    WHERE m.type = 'group'
      AND m.reciever_id = ?
          AND m.created_at < ?
    ORDER BY m.created_at DESC
    LIMIT ?
) AS paged
ORDER BY created_at ASC;
	`, idGroup, before, limit)
	if err != nil {
		log.Println("DB error:", err)
		return nil, err
	}
	defer rows.Close()

	res := []structs.Message{}
	for rows.Next() {
		var message structs.Message
		err := rows.Scan(&message.Id, &message.Content, &message.Sender.Id, &message.Created_at, &message.Sender.Avatar, &message.Sender.Firstname, &message.Sender.Lastname)
		if err != nil {
			log.Println("DB error:", err)
			return nil, err
		}

		res = append(res, message)
	}
	return res, err
}
