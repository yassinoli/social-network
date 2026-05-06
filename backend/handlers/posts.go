package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"social-network/helpers"
	"social-network/models/structs"
)


func (app *App) PostsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "Method Not Allowed"})
		return
	}

	userID, ok := r.Context().Value(idG).(string)
	if !ok || userID == "" {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	posts, err := app.GetAllPosts(r)
	if err != nil {
		fmt.Println("GET ALL POSTS ERROR:", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.ApiError{Error: "Cannot get posts"})
		return
	}

	visiblePostIDs := make(map[string]bool, len(posts))
	for _, post := range posts {
		visiblePostIDs[post.Id] = true
	}

	comments, err := app.GetAllComments(visiblePostIDs)
	if err != nil {
		fmt.Println("GET ALL COMMENTS ERROR:", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.ApiError{Error: "Cannot get comments"})
		return
	}

	followers, err := app.GetFollowers(userID)
	if err != nil {
		fmt.Println("GET FOLLOWERS ERROR:", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.ApiError{Error: "Cannot get followers"})
		return
	}

	likes, err := app.GetAllLikes()
	if err != nil {
		fmt.Println("GET ALL LIKES ERROR:", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.ApiError{Error: "Cannot get likes"})
		return
	}

	homePage := structs.Homepage{
		Posts:     posts,
		Comment:   comments,
		Likes:     likes,
		Followers: followers,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(homePage)
}

func (app *App) CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID := r.Context().Value(idG).(string)

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "Method Not Allowed"})
		return
	}

	errParse := r.ParseMultipartForm(10 << 20)
	if errParse != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to parse form"})
		return
	}

	description, ok := r.PostForm["description"]
	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Description is required"})
		return
	}

	description[0] = strings.ReplaceAll(description[0], "\r", "")
	description[0] = strings.TrimSpace(description[0])

	if len(description[0]) > 1000 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Description must be less than 1000 characters"})
		return
	}
	if len(description[0]) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Please provide a description"})
		return
	}

	privacy := r.FormValue("privacy")
	if privacy == "" {
		privacy = "public"
	}
	if privacy != "public" && privacy != "followers" && privacy != "private" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid privacy value"})
		return
	}

	// Validate: private post must have at least one recipient
	selectedFollowers := r.Form["selectedFollowers"]
	if privacy == "private" && len(selectedFollowers) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Please select at least one follower for a private post"})
		return
	}

	imagePath := ""
	imageFile, fileHeader, err := r.FormFile("choose-file")
	if err != nil {
		if err != http.ErrMissingFile {
			fmt.Println("FORM FILE ERROR:", err)
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "Internal Server Error"})
			return
		}
		if len(r.MultipartForm.File) > 0 {
			fmt.Println("FILE UPLOAD ERROR:", err)
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Invalid file upload"})
			return
		}
	} else {
		defer imageFile.Close()

		if !helpers.IsAllowedImageExtension(fileHeader.Filename) {
			fmt.Println("INVALID IMAGE EXTENSION:", fileHeader.Filename)
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Invalid image extension. Only jpg, jpeg, png, gif, webp allowed"})
			return
		}

		if !helpers.IsRealImage(imageFile) {
			fmt.Println("INVALID IMAGE CONTENT TYPE:", fileHeader.Filename)
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Invalid file content. Only image files are allowed"})
			return
		}

		const maxSize = 2 * 1024 * 1024
		if fileHeader.Size > maxSize {
			fmt.Println("IMAGE TOO LARGE:", fileHeader.Size)
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Image size must be less than 2 MB"})
			return
		}

		imgName := uuid.New().String() + strings.ToLower(filepath.Ext(fileHeader.Filename))
		file, errCreate := os.Create("./static/upload/" + imgName)
		if errCreate != nil {
			fmt.Println("CREATE ERROR:", errCreate)
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "Failed to save image"})
			return
		}
		defer file.Close()

		_, errCopy := io.Copy(file, imageFile)
		if errCopy != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "Failed to save image"})
			return
		}
		imagePath = "/static/upload/" + imgName
	}

	// Insert the post
	postID := uuid.New().String()
	timeNow := time.Now().Format("2006-01-02 15:04:05")

	queryInsertPost := `INSERT INTO posts (id, author_id, content, image_path, privacy, created_at, updated_at) 
	                    VALUES (?, ?, ?, ?, ?, ?, ?)`
	_, err = app.DB.Exec(queryInsertPost, postID, userID, description[0], imagePath, privacy, timeNow, timeNow)
	if err != nil {
		fmt.Println("INSERT ERROR:", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to create post"})
		return
	}

	// Insert recipients for private posts
	if privacy == "private" {
		for _, followerID := range selectedFollowers {
			followerID = strings.TrimSpace(followerID)
			if followerID == "" {
				continue
			}
			if !app.IsFollower(followerID, userID) {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(map[string]string{"error": "Selected users must be followers"})
				return
			}
			recipientID := uuid.New().String()
			_, err = app.DB.Exec(
				`INSERT INTO post_recipients (id, post_id, user_id) VALUES (?, ?, ?)`,
				recipientID, postID, followerID,
			)
			if err != nil {
				fmt.Println("INSERT RECIPIENT ERROR:", err)
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(map[string]string{"error": "Failed to save post recipients"})
				return
			}
		}
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
	})
}

func (app *App) LikePostHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID := r.Context().Value(idG)
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "Method Not Allowed"})
		return
	}

	postIDStr := r.FormValue("postId")
	if postIDStr == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "postId is required"})
		return
	}

	var postExists int
	err := app.DB.QueryRow("SELECT COUNT(*) FROM posts WHERE id = ?", postIDStr).Scan(&postExists)
	if err != nil || postExists == 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Post not found"})
		return
	}

	// SELECT COUNT(*) : “Count how many rows exist in a table (or match a condition)”
	var count int
	err = app.DB.QueryRow("SELECT COUNT(*) FROM post_reactions WHERE userId = ? AND postId = ?", userID, postIDStr).Scan(&count)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Internal Server Error"})
		return
	}

	if count > 0 {
		// Already liked  remove it
		_, err = app.DB.Exec("DELETE FROM post_reactions WHERE userId = ? AND postId = ?", userID, postIDStr)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "Failed to remove like"})
			return
		}
	} else {
		// Not liked yet  add it
		_, err = app.DB.Exec("INSERT INTO post_reactions (userId, postId) VALUES (?, ?)", userID, postIDStr)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "Failed to add like"})
			return
		}
	}

	// Compter le total des likes
	var likesCount int
	err = app.DB.QueryRow("SELECT COUNT(*) FROM post_reactions WHERE postId = ?", postIDStr).Scan(&likesCount)
	if err != nil {
		likesCount = 0
	}

	var liked bool
	if count == 0 {
		liked = true
	} else {
		liked = false
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"likesCount": likesCount,
		"liked":      liked,
		"message":    "Reaction processed successfully",
	})
}
