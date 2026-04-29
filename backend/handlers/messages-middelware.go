package handlers

import (
	"context"
	"fmt"
	"net/http"

	"social-network/models/structs"
)

func (app *App) Checksession(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		cookie, err := r.Cookie("session")
		token := r.URL.Query().Get("session")
		if token != "" {
			err = nil
			cookie = &http.Cookie{Name: "session", Value: token}

		}
		if err != nil || (cookie.Value == "" && token == "") {
			fmt.Println("nooo session")
			return
		}

		var userExists structs.User
		err = app.DB.QueryRow("SELECT id, first_name, last_name ,avatar_path, nickname FROM users WHERE sessionTocken = ?", cookie.Value).Scan(&userExists.Id, &userExists.Firstname, &userExists.Lastname, &userExists.Avatar, &userExists.Username)
		if err != nil {
			fmt.Println("Error occurred while scanning user data:", err)
			return
		}
		ctx := r.Context()
		ctx = context.WithValue(ctx, "user", userExists)
		r = r.WithContext(ctx)

		next(w, r)
	}
}
