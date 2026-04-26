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

	"social-network/helpers"
	"social-network/models/structs"

	"github.com/google/uuid"
)

func (app *App) PostsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID := r.Context().Value(UserKey)
	fmt.Println("USER ID IN POSTS HANDLER:", userID)

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "Method Not Allowed"})
		return
	}

	var homePage structs.Homepage

	posts, err := app.GetAllPosts(r)
	if err != nil {
		fmt.Println("GET ALL POSTS ERROR:", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.ApiError{Error: "Cannot get posts"})
		return
	}
	homePage.Posts = posts

	comments, err := app.GetAllComments()
	if err != nil {
		fmt.Println("GET ALL COMMENTS ERROR:", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.ApiError{Error: "Cannot get comments"})
		return
	}
	likes, err := app.GetAllLikes()
	if err != nil {
		fmt.Println("GET ALL LIKES ERROR:", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.ApiError{Error: "Cannot get likes"})
		return
	}
	homePage.Comment = comments
	homePage.Likes = likes
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(homePage)
}

func (app *App) CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID := r.Context().Value(UserKey)
	fmt.Println("USER ID IN CREATE POST HANDLER:", userID)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "Method Not Allowed"})
		return
	}

	println("------------------------------")
	errParse := r.ParseMultipartForm(10 << 20)
	if errParse != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to parse form"})
		return
	}

	// fake session — remplacer par la vraie session plus tard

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
	println("++++++++++++++++++++++++++")
	privacy := r.FormValue("privacy")

	if privacy == "" {
		privacy = "public"
	}
	if privacy != "public" && privacy != "followers" && privacy != "private" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid privacy value"})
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

		if !helpers.IsRealImage(fileHeader.Filename) {
			fmt.Println("INVALID IMAGE EXTENSION:", fileHeader.Filename)
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Invalid image extension. Only jpg, jpeg, png, gif allowed"})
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

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":     true,
		"message":     "Post created successfully",
		"postId":      postID,
		"description": description[0],
		"imageUrl":    imagePath,
		"privacy":     privacy,
		"date":        timeNow,
	})
}

// func (app *App) IsFollower()
func (app *App) PostViewerHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
}

func (app *App) DeletePostHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
}

func (app *App) LikePostHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID := r.Context().Value(UserKey)
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "Method Not Allowed"})
		return
	}

	// cookie, err := r.Cookie("session")
	// if err != nil || cookie.Value == "" {
	// 	w.WriteHeader(http.StatusUnauthorized)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Please login first"})
	// 	return
	// }

	// var userID int
	// err = database.DataBase.QueryRow("SELECT id FROM users WHERE session = ?", cookie.Value).Scan(&userID)
	// if err == sql.ErrNoRows {
	// 	w.WriteHeader(http.StatusUnauthorized)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Invalid session"})
	// 	return
	// } else if err != nil {
	// 	w.WriteHeader(http.StatusInternalServerError)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Internal Server Error"})
	// 	return
	// }

	// if err := r.ParseForm(); err != nil {
	// 	w.WriteHeader(http.StatusBadRequest)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Invalid form data"})
	// 	return
	// }
	postIDStr := r.FormValue("postId")
	if postIDStr == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "postId is required"})
		return
	}

	// postID, err := strconv.Atoi(postIDStr)
	// if err != nil || postID <= 0 {
	// 	w.WriteHeader(http.StatusBadRequest)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Invalid post ID"})
	// 	return
	// }

	// Vérifier que le post existe
	var postExists int
	err := app.DB.QueryRow("SELECT COUNT(*) FROM posts WHERE id = ?", postIDStr).Scan(&postExists)
	if err != nil || postExists == 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Post not found"})
		return
	}

	// Vérifier si le like existe déjà
	// SELECT COUNT(*) : “Count how many rows exist in a table (or match a condition)”
	var count int
	err = app.DB.QueryRow("SELECT COUNT(*) FROM post_reactions WHERE userId = ? AND postId = ?", userID, postIDStr).Scan(&count)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Internal Server Error"})
		return
	}

	if count > 0 {
		// Already liked → remove it
		_, err = app.DB.Exec("DELETE FROM post_reactions WHERE userId = ? AND postId = ?", userID, postIDStr)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "Failed to remove like"})
			return
		}
	} else {
		// Not liked yet → add it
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

	// Est-ce que l'utilisateur a liké maintenant ?
	var liked bool
	if count == 0 {
		liked = true // on vient d'ajouter
	} else {
		liked = false // on vient de supprimer
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"likesCount": likesCount,
		"liked":      liked,
		"message":    "Reaction processed successfully",
	})
}

func (app *App) UnlikePostHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
}
