package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	models "social-network/models/structs"

	"github.com/gorilla/websocket"
)

const (
	WriteWait  = 10 * time.Second
	PongWait   = 60 * time.Second
	PingPeriod = (PongWait * 9) / 10
)

type ClientsHub struct {
	Clients    map[*Client]bool
	Broadcast  chan []byte
	Register   chan *Client
	Unregister chan *Client
	UpdateUi   chan []byte
}

type Client struct {
	ID   int
	Hub  *ClientsHub
	Conn *websocket.Conn
	Send chan []byte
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
			dataObj := map[string]interface{}{
				"receiverID": originalReq.ReceiverID,
				"content":    originalReq.Content,
			}

			jsonData, err := json.Marshal(dataObj)
			if err != nil {
				fmt.Println(err)
			}

			req, err := http.NewRequest("POST", "http://localhost:8080/api/send-message",
				bytes.NewBuffer(jsonData))
			if err != nil {
				fmt.Println(err)
			}

			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Basic "+originalReq.SessionID) // Your sessionID as base64(username:password)

			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				fmt.Println(err)
			}
			defer resp.Body.Close()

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
	Upgrader := websocket.Upgrader{}
	w.Header().Set("Content-Type", "application/json")

	var user models.UserLogInInfo
	// sessionID := r.URL.Query().Get("sessionID")

	// check if the user is logged in
	// user.UserID, user.Username, user.LoggedIn = SessionChecker(app, sessionID)
	if !user.LoggedIn || user.UserID == 0 {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(models.ApiError{Error: "unauthorized"})
		return
	}

	conn, err := Upgrader.Upgrade(w, r, nil)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.ApiError{Error: "Upgrade failed"})
		return
	}

	client := &Client{
		ID:   user.UserID,
		Hub:  app.Hub,
		Conn: conn,
		Send: make(chan []byte, 256),
	}

	client.Hub.Register <- client

	go client.WriteToSocketConnection()
	go client.ReadFromSocketConnection()
}

func (h *ClientsHub) Run() {
	type UpdateUi struct {
		Message bool `json:"updateUi"`
	}
	updateData := &UpdateUi{
		Message: true,
	}
	data, _ := json.Marshal(updateData)
	for {
		select {
		case client := <-h.Register:
			h.Clients[client] = true
			BroadcastMessage(h, data)
		case client := <-h.Unregister:
			if _, ok := h.Clients[client]; ok {
				delete(h.Clients, client)
				close(client.Send)
			}
			BroadcastMessage(h, data)
		case message := <-h.Broadcast:
			type MessagePayload struct {
				UserID     int    `json:"id"`
				ReceiverID int    `json:"receiverID"`
				Content    string `json:"content"`
			}
			var MessageAsJson MessagePayload
			json.Unmarshal(message, &MessageAsJson)
			for client := range h.Clients {
				if client.ID == MessageAsJson.UserID || client.ID == MessageAsJson.ReceiverID {
					select {
					case client.Send <- message:
						// Sent OK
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

func BroadcastMessage(h *ClientsHub, message []byte) {
	for client := range h.Clients {
		select {
		case client.Send <- message:
		default:
			close(client.Send)
			delete(h.Clients, client)
		}
	}
}
