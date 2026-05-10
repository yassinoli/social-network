package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"social-network/models/structs"

	"github.com/gorilla/websocket"
)

const (
	WriteWait  = 10 * time.Second
	PongWait   = 60 * time.Second
	PingPeriod = (PongWait * 9) / 10
)

type ClientsHub struct {
	Clients        map[*Client]bool
	Broadcast      chan []byte
	Register       chan *Client
	Unregister     chan *Client
	UpdateUi       chan []byte
	GetOnlineUsers chan chan []string
	Onlinemap      map[string]int
	Logout         chan *Client
	UpdateList     chan []*Client
}

type Client struct {
	ID      string
	Hub     *ClientsHub
	Conn    *websocket.Conn
	Send    chan []byte
	friends map[string]*structs.User
}
type UpdateUi struct {
	Type    string                   `json:"type"`
	Message bool                     `json:"updateUi"`
	Friends map[string]*structs.User `json:"friends"`
	Id      string                   `json:"id"`
}

func (c *Client) ReadFromSocketConnection() {
	// make sure to unregiter a clients from the HUB & close the connection
	defer func() {
		c.Hub.Unregister <- c
		c.Conn.Close()
	}()

	// limit messages sizes also set a timeout for upcomming messages
	c.Conn.SetReadDeadline(time.Now().Add(PongWait))

	// heartbeat: Reset deadline on pong from client
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(PongWait))
		return nil
	})

	for {
		_, message, err := c.Conn.ReadMessage() // Blocks until data
		if err != nil {
			log.Printf("Client read error: %v", err)
			break
		}

		message = bytes.TrimSpace(message)

		type newMessageRequest struct {
			Type         string `json:"type"`
			UserID       int    `json:"id"`
			SessionID    string `json:"sessionID"`
			ReceiverID   int    `json:"receiverID"`
			ReceiverName string `json:"receiverName"`
			Content      string `json:"content"`
		}

		var originalReq newMessageRequest
		json.Unmarshal(message, &originalReq)
		if originalReq.Type == "typingInProgress" {
			type typingInProgress struct {
				Message    bool `json:"typingInProgress"`
				UserID     int  `json:"id"`
				ReceiverID int  `json:"receiverID"`
			}

			informUser := &typingInProgress{
				Message:    true,
				UserID:     originalReq.UserID,
				ReceiverID: originalReq.ReceiverID,
			}

			data, _ := json.Marshal(informUser)
			c.Hub.Broadcast <- data
		} else {
			type safeData struct {
				UserID       int    `json:"id"`
				ReceiverID   int    `json:"receiverID"`
				ReceiverName string `json:"receiverName"`
				Content      string `json:"content"`
			}

			safe := &safeData{
				UserID:       originalReq.UserID,
				ReceiverID:   originalReq.ReceiverID,
				ReceiverName: originalReq.ReceiverName,
				Content:      originalReq.Content,
			}
			safeAsBytes, _ := json.Marshal(safe)
			c.Hub.Broadcast <- safeAsBytes
		}

	}
}

func (c *Client) WriteToSocketConnection() {
	ticker := time.NewTicker(PingPeriod)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(WriteWait))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			// Get writer (batches multiple messages efficiently)
			w, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(WriteWait))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (app *App) ServeWsHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("WebSocket endpoint hit")
	Upgrader := websocket.Upgrader{}

	Upgrader.CheckOrigin = func(r *http.Request) bool {
		return true
	}
	w.Header().Set("Content-Type", "application/json")

	userID, ok := r.Context().Value(idG).(string)
	if !ok {
		fmt.Println("User not found in context")
		// handle error
		return
	}

	// check if the user is logged in
	// user.UserID, user.Username, user.LoggedIn = SessionChecker(app, sessionID)
	if userID == "" {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(structs.ApiError{Error: "unauthorized"})
		return
	}

	conn, err := Upgrader.Upgrade(w, r, nil)
	if err != nil {

		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.ApiError{Error: "Upgrade failed"})
		return
	}
	friends, err := ExtractUserFolowingAndFollowers(app, userID)
	if err != nil {
		SendResponceStatus(w, http.StatusInternalServerError, "server")
		return
	}
	client := &Client{
		ID:      userID,
		Hub:     app.Hub,
		Conn:    conn,
		Send:    make(chan []byte, 256),
		friends: friends,
	}

	client.Hub.Register <- client

	go client.WriteToSocketConnection()
	go client.ReadFromSocketConnection()
}

func (h *ClientsHub) Run() {
	updateData := &UpdateUi{
		Type: "log",
	}

	for {
		select {
		case client := <-h.Register:
			h.Clients[client] = true
			updateData.Friends = client.friends
			updateData.Id = client.ID
			updateData.Message = true
			h.Onlinemap[client.ID]++
			BroadcastMessage(h, updateData)
		case client := <-h.Unregister:
			if _, ok := h.Clients[client]; ok {
				updateData.Id = client.ID
				h.Onlinemap[client.ID]--
				if h.Onlinemap[client.ID] == 0 {
					updateData.Friends = client.friends
					updateData.Message = false
					BroadcastMessage(h, updateData)
				}
				delete(h.Clients, client)
				close(client.Send)
			}

		case response := <-h.GetOnlineUsers:
			users := make([]string, 0, len(h.Clients))

			for c := range h.Clients {
				users = append(users, c.ID)
			}

			response <- users
		case client := <-h.Logout:
			for c := range h.Clients {
				if c.ID == client.ID {
					c.friends = client.friends
					c.Conn.Close()
				}
			}
		case clientUpdate := <-h.UpdateList:
			for c := range h.Clients {
				if c.ID == clientUpdate[0].ID || c.ID == clientUpdate[1].ID {
					if c.ID == clientUpdate[0].ID {
						c.friends = clientUpdate[0].friends
					} else {
						c.friends = clientUpdate[1].friends
					}

				}
			}

		case message := <-h.Broadcast:
			var MessageAsJson structs.Message
			json.Unmarshal(message, &MessageAsJson)
			if MessageAsJson.Type == "private" {
				for client := range h.Clients {
					if client.ID == MessageAsJson.Sender.Id || client.ID == MessageAsJson.Reciver.Id {
						if MessageAsJson.OnlyMe && client.ID != MessageAsJson.Sender.Id {
							continue
						}
						select {
						case client.Send <- message:
						default:
							// Client full, close it
							close(client.Send)
							delete(h.Clients, client)
						}
					}
				}
			} else {
				for client := range h.Clients {
					if _, OK := MessageAsJson.GroupRecivers[client.ID]; OK {
						select {
						case client.Send <- message:
						default:
							// Client full, close it
							close(client.Send)
							delete(h.Clients, client)
						}
					}
				}
			}

		}

	}
}

func BroadcastMessage(h *ClientsHub, message *UpdateUi) {
	data, _ := json.Marshal(message)

	for client := range h.Clients {
		if _, ok := message.Friends[client.ID]; ok {
			select {
			case client.Send <- data:
			default:
				close(client.Send)
				delete(h.Clients, client)
			}
		}
	}
}
func GetOnlineUsers(h *ClientsHub) []string {

	response := make(chan []string)

	h.GetOnlineUsers <- response

	return <-response
}
