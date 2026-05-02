package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"social-network/handlers"
)

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		// ← Ajoute ça pour laisser passer /static/ sans bloquer
		if strings.HasPrefix(r.URL.Path, "/static/") {
			next.ServeHTTP(w, r)
			return
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	execPath, _ := os.Getwd()
	staticPath := filepath.Join(execPath, "static")
	fmt.Println("Serving static from:", staticPath)

	// start by init db
	db := handlers.InitDB()

	// init visitors for rate limiter
	visitors := &handlers.Visitors{
		IPs: make(map[string]*handlers.RateLimiter),
	}

	// init also the hub for web socket connections
	hub := &handlers.ClientsHub{
		Broadcast:  make(chan []byte),
		Register:   make(chan *handlers.Client),
		Unregister: make(chan *handlers.Client),
		Clients:    make(map[*handlers.Client]bool),
		UpdateUi:   make(chan []byte),
	}

	// init app with all those structs
	app := &handlers.App{
		DB:       db,
		Visitors: visitors,
		Hub:      hub,
	}

	// run a runner for web socket
	go hub.Run()

	// start the register
	mux := http.NewServeMux()

	// AUTHENTICATION
	mux.HandleFunc("/api/login", app.LoginHandler)
	mux.HandleFunc("/api/register", app.RegisterHandler)
	mux.HandleFunc("/api/logout", app.LogoutHandler)

	// USERS & PROFILES
	mux.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("./uploads"))))
	mux.HandleFunc("/api/users", app.UsersHandler)
	mux.HandleFunc("/api/users/{user_id}", app.ProfileHandler)
	// mux.HandleFunc("/api/profile/{id}", app.ProfileHandler)
	mux.HandleFunc("/api/users/{id}/privacy", app.ToggleProfilePublicHandler)
	// mux.HandleFunc("/api/profile/{id}/public", app.ToggleProfilePublicHandler)
	mux.HandleFunc("/api/profile/{id}/update", app.UpdateProfileHandler)
	mux.HandleFunc("/api/users/{id}/posts", app.GetPostsHandler)
	mux.HandleFunc("/api/users/{id}/followers", app.GetFollowersHandler)
	mux.HandleFunc("/api/users/{id}/following", app.GetFollowingHandler)

	// FOLLOWERS
	mux.HandleFunc("/api/follow/{id}", app.FollowRequestHandler)
	mux.HandleFunc("/api/unfollow/{id}", app.UnfollowHandler)
	mux.HandleFunc("/api/follow-requests/{id}/accept", app.AcceptFollowRequestHandler)
	mux.HandleFunc("/api/follow-requests/{id}/decline", app.DeclineFollowRequestHandler)

	// POSTS
	mux.Handle("/static/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Static request:", r.URL.Path)
		http.StripPrefix("/static/", http.FileServer(http.Dir(staticPath))).ServeHTTP(w, r)
	}))
	mux.HandleFunc("/api/posts", app.PostsHandler)
	mux.HandleFunc("/api/create-post", app.CreatePostHandler)
	mux.HandleFunc("/api/like-post", app.LikePostHandler)

	// COMMENTS
	mux.HandleFunc("/api/add-comment", app.AddCommentHandler)

	// GROUPS
	mux.HandleFunc("/api/groups", app.GroupsHandler) // Browse all groups
	mux.HandleFunc("/api/create-group", app.CreateGroupHandler)
	mux.HandleFunc("/api/group/{id}", app.GroupHandler)
	mux.HandleFunc("/api/group/{id}/join-request", app.GroupJoinRequestHandler)
	mux.HandleFunc("/api/group/{id}/join-requests", app.GetGroupJoinRequestsHandler)
	mux.HandleFunc("/api/group/{id}/leave", app.LeaveGroupHandler)
	mux.HandleFunc("/api/group/{id}/invite", app.InviteToGroupHandler)
	mux.HandleFunc("/api/group/{id}/invite/accept", app.AcceptGroupInvitationHandler)
	mux.HandleFunc("/api/group/{id}/invite/decline", app.DeclineGroupInvitationHandler)
	mux.HandleFunc("/api/group/{id}/invite-candidates", app.GroupInviteCandidatesHandler)
	mux.HandleFunc("/api/group/{id}/join-requests/accept", app.AcceptGroupJoinHandler)
	mux.HandleFunc("/api/group/{id}/join-requests/decline", app.DeclineGroupJoinHandler)
	mux.HandleFunc("/api/group/{id}/create-post", app.CreatePostInGroupHandler)
	mux.HandleFunc("/api/group/{id}/posts", app.GetPostsGroupHandler)
	mux.HandleFunc("/api/group/post/{id}/reaction", app.GroupPostReactionHandler)
	mux.HandleFunc("/api/group/post/{id}/comments", app.AddGroupPostCommentHandler)
	mux.HandleFunc("/api/group/comment/{id}/reaction", app.GroupCommentReactionHandler)
	mux.HandleFunc("/api/group/{id}/GroupUsers", app.GetUsersGroup)

	// EVENTS (dans les groupes)
	mux.HandleFunc("/api/group/{id}/create-event", app.CreateGroupEventHandler)
	mux.HandleFunc("/api/event/{id}", app.DisplayEvent)
	mux.HandleFunc("/api/event/{id}/going", app.EventGoingHandler)
	mux.HandleFunc("/api/event/{id}/not-going", app.EventNotGoingHandler)
	mux.HandleFunc("/api/group/{id}/events", app.DisplayAllEvents)

	// CHATS & MESSAGES
	mux.HandleFunc("/api/send-message", app.SendMessageHandler)
	mux.HandleFunc("/api/messages", app.FollowersList)
	mux.HandleFunc("/api/messages/chat", app.MessagesHandler)
	mux.HandleFunc("/api/group/chat", app.GroupChatHandler)

	// NOTIFICATIONS
	mux.HandleFunc("/api/notifications", app.NotificationsHandler)
	mux.HandleFunc("/api/notifications/{id}/read", app.MarkNotificationReadHandler)

	// WEBSOCKET
	mux.HandleFunc("/api/ws", app.ServeWsHandler) // Chats temps réel + notifications

	// UPLOADS (images, avatars)
	mux.HandleFunc("/api/upload-avatar", app.UploadAvatarHandler)
	mux.HandleFunc("/api/upload-post-image", app.UploadPostImageHandler)

	// middlewares — CORS first, then rate limiter
	handler := corsMiddleware(app.RateLimitMiddleware(app.AuthMiddleware(mux)))

	// start the server app
	fmt.Println("Server started at http://localhost:8080/")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		fmt.Printf("failed to start server: %v\n", err)
	}
}
