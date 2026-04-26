package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	
    "social-network/models/structs"

)

func (app *App) MessagesHandlerMidelware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		Ofsset := r.URL.Query().Get("Ofsset")
		FollowerID := r.URL.Query().Get("friend")
		userID := r.Context().Value("userID")
		if Ofsset == "" || FollowerID == "" {
			fmt.Println("there is no ofsset")
			return
		}

		threadId, err := GetchatThreadID(app, FollowerID, userID)
		if err != nil {
			fmt.Println("internalserver reading from db")
			return
		}
		if threadId == "" {
			follow, err := DoHeFollowMe(FollowerID, userID, app)
			if err != nil {
				fmt.Println("FoLOOW internalserver reading from db")
				return
			}
			if !follow {
				fmt.Println("u are not following this perrson and he niether")
				return
			}
			err = CreatThread(FollowerID, userID, app)
			if err != nil {
				fmt.Println("CreatThread internalserver reading from db")
				return
			}
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(structs.Message{})
			return

		}

		next.ServeHTTP(w, r)
	})
}
