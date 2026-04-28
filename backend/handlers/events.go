package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

type EventResponse struct {
	ID              string `json:"id"`
	GroupID         string `json:"groupId"`
	Title           string `json:"title"`
	Description     string `json:"description"`
	Date            string `json:"date"`
	CreatedBy       string `json:"createdBy"`
	CreatedAt       string `json:"createdAt"`
	GoingCount      int    `json:"goingCount"`
	NotGoingCount   int    `json:"notGoingCount"`
	CurrentResponse string `json:"currentResponse"`
}

func (app *App) CreateGroupEventHandler(w http.ResponseWriter, r *http.Request) {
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
		if errors.Is(err, sql.ErrNoRows) {
			fmt.Println("Group not found", http.StatusNotFound)
			return
		}
		fmt.Println("Failed to fetch group", http.StatusInternalServerError)
		return
	}

	if !group.IsMember {
		fmt.Println("You must be a member to create an event", http.StatusForbidden)
		return
	}

	var payload struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Date        string `json:"date"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		fmt.Println("Invalid request body", http.StatusBadRequest)
		return
	}

	payload.Title = strings.TrimSpace(payload.Title)
	payload.Description = strings.TrimSpace(payload.Description)
	payload.Date = strings.TrimSpace(payload.Date)
	if payload.Title == "" || payload.Date == "" {
		fmt.Println("Title and date are required", http.StatusBadRequest)
		return
	}

	fn := r.Context().Value(firstNameG).(string)
	ln := r.Context().Value(lastNameG).(string)

	eventID := uuid.New().String()
	_, err = app.DB.Exec(`
		INSERT INTO events (id, group_id, title, description, event_date, created_by)
		VALUES (?, ?, ?, ?, ?, ?)
	`, eventID, groupID, payload.Title, payload.Description, payload.Date, fn+" "+ln)
	if err != nil {
		fmt.Println("Failed to create event", http.StatusInternalServerError)
		return
	}

	event, err := app.getEventByID(eventID, userID)
	if err != nil {
		fmt.Println("Failed to fetch event", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(event)
}

func (app *App) GetGroupEventsHandler(w http.ResponseWriter, r *http.Request) {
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
			fmt.Println("Group not found", http.StatusNotFound)
			return
		}
		fmt.Println("Failed to fetch group", http.StatusInternalServerError)
		return
	}

	if group.Type == "private" && !group.IsMember {
		fmt.Println("You are not a member of this group", http.StatusForbidden)
		return
	}

	rows, err := app.DB.Query(`
		SELECT id, group_id, title, COALESCE(description, ''), event_date, created_by, created_at
		FROM events
		WHERE group_id = ?
		ORDER BY event_date ASC, created_at DESC
	`, groupID)
	if err != nil {
		fmt.Println("Failed to fetch events", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	events := []EventResponse{}
	for rows.Next() {
		var event EventResponse
		if err := rows.Scan(
			&event.ID,
			&event.GroupID,
			&event.Title,
			&event.Description,
			&event.Date,
			&event.CreatedBy,
			&event.CreatedAt,
		); err != nil {
			fmt.Println("Failed to fetch events", http.StatusInternalServerError)
			return
		}

		if err := app.fillEventCounts(&event, userID); err != nil {
			fmt.Println("Failed to fetch event responses", http.StatusInternalServerError)
			return
		}

		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		fmt.Println("Failed to fetch events", http.StatusInternalServerError)
		return
	}

	_ = json.NewEncoder(w).Encode(events)
}

func (app *App) updateEventResponse(w http.ResponseWriter, r *http.Request, response string) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		fmt.Println("Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	eventID := r.PathValue("id")
	userID := r.Context().Value(idG).(string)

	var groupID string
	err := app.DB.QueryRow(`SELECT group_id FROM events WHERE id = ?`, eventID).Scan(&groupID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			fmt.Println("Event not found", http.StatusNotFound)
			return
		}
		fmt.Println("Failed to fetch event", http.StatusInternalServerError)
		return
	}

	group, err := app.canAccessGroupContent(groupID, userID)
	if err != nil {
		fmt.Println("Failed to fetch group", http.StatusInternalServerError)
		return
	}

	if !group.IsMember {
		fmt.Println("You must be a member to respond to this event", http.StatusForbidden)
		return
	}

	responseID := uuid.New().String()
	_, err = app.DB.Exec(`
		INSERT INTO event_responses (id, event_id, user_id, response)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(event_id, user_id) DO UPDATE SET
			response = excluded.response,
			responded_at = CURRENT_TIMESTAMP
	`, responseID, eventID, userID, response)
	if err != nil {
		fmt.Println("Failed to update response", http.StatusInternalServerError)
		return
	}

	event, err := app.getEventByID(eventID, userID)
	if err != nil {
		fmt.Println("Failed to fetch updated event", http.StatusInternalServerError)
		return
	}

	_ = json.NewEncoder(w).Encode(event)
}

func (app *App) EventGoingHandler(w http.ResponseWriter, r *http.Request) {
	app.updateEventResponse(w, r, "going")
}

func (app *App) EventNotGoingHandler(w http.ResponseWriter, r *http.Request) {
	app.updateEventResponse(w, r, "not_going")
}

func (app *App) getEventByID(eventID string, userID string) (EventResponse, error) {
	var event EventResponse
	err := app.DB.QueryRow(`
		SELECT id, group_id, title, COALESCE(description, ''), event_date, created_by, created_at
		FROM events
		WHERE id = ?
	`, eventID).Scan(
		&event.ID,
		&event.GroupID,
		&event.Title,
		&event.Description,
		&event.Date,
		&event.CreatedBy,
		&event.CreatedAt,
	)
	if err != nil {
		return event, err
	}

	err = app.fillEventCounts(&event, userID)
	return event, err
}

func (app *App) fillEventCounts(event *EventResponse, userID string) error {
	return app.DB.QueryRow(`
		SELECT
			COALESCE(SUM(CASE WHEN response = 'going' THEN 1 ELSE 0 END), 0) AS going_count,
			COALESCE(SUM(CASE WHEN response = 'not_going' THEN 1 ELSE 0 END), 0) AS not_going_count,
			COALESCE(MAX(CASE WHEN user_id = ? THEN response END), '')
		FROM event_responses
		WHERE event_id = ?
	`, userID, event.ID).Scan(&event.GoingCount, &event.NotGoingCount, &event.CurrentResponse)
}

func (app *App) DisplayEvent(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		fmt.Println("Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	eventID := r.PathValue("id")
	userID := r.Context().Value(idG).(string)

	event, err := app.getEventByID(eventID, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			fmt.Println("Event not found", http.StatusNotFound)
			return
		}
		fmt.Println("Failed to fetch event", http.StatusInternalServerError)
		return
	}

	group, err := app.canAccessGroupContent(event.GroupID, userID)
	if err != nil {
		fmt.Println("Failed to fetch group", http.StatusInternalServerError)
		return
	}

	if group.Type == "private" && !group.IsMember {
		fmt.Println("You are not allowed to view this event", http.StatusForbidden)
		return
	}

	_ = json.NewEncoder(w).Encode(event)
}

func (app *App) DisplayAllEvents(w http.ResponseWriter, r *http.Request) {
	app.GetGroupEventsHandler(w, r)
}
