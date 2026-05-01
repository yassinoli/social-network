package handlers

import (
	"context"
	"fmt"
	"net/http"
	"sort"

	"social-network/models/structs"
)

func (app *App) GetAllPosts(r *http.Request) ([]structs.Post, error) {
	ctx := r.Context()

	query := `SELECT id, author_id, content, image_path, privacy, created_at FROM posts`
	posts, err := app.SelectAllPosts(query)
	if err != nil {
		fmt.Println("GET ALL POSTS ERROR:", err)
		return nil, err
	}
	var visiblePosts []structs.Post
	for _, post := range posts {
		if app.CanSeePost(ctx, post) {
			visiblePosts = append(visiblePosts, post)
		}
	}

	return visiblePosts, nil
}

func (app *App) CanSeePost(ctx context.Context, post structs.Post) bool {
	var userID string = ctx.Value(idG).(string)
	if post.UserID == userID {
		return true
	}
	if post.Privacy == "private" && post.UserID != userID {
		return false
	}
	if post.Privacy == "private" && post.UserID == userID {
		return true
	}
	if post.Privacy == "public" {
		return true
	}
	if post.Privacy == "followers" && app.IsFollower(userID, post.UserID) {
		return true
	}
	return false
}

func (app *App) IsFollower(userID string, authorID string) bool {
	var exists bool
	err := app.DB.QueryRow(
		"SELECT EXISTS(SELECT 1 FROM followers WHERE follower_id = ? AND following_id = ?)",
		userID,
		authorID,
	).Scan(&exists)
	if err != nil {
		return false
	}
	if exists {
		return true
	}
	return false
}

func (app *App) SelectAllPosts(query string) ([]structs.Post, error) {
	rows, err := app.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []structs.Post

	for rows.Next() {
		var p structs.Post
		err := rows.Scan(
			&p.Id,
			&p.UserID,
			&p.Content,
			&p.ImagePath,
			&p.Privacy,
			&p.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		posts = append(posts, p)
	}
	SortPostsByDate(posts)
	return posts, nil
}

func SortPostsByDate(posts []structs.Post) {
	sort.Slice(posts, func(i, j int) bool {
		return posts[i].CreatedAt.After(posts[j].CreatedAt)
	})
}

func (app *App) GetAllComments() (map[string][]structs.Comment, error) {
	query := `SELECT id, post_id, author_id,author_name, content, image_path, created_at FROM comments`
	return app.SelectAllComments(query)
}

func (app *App) SelectAllComments(query string) (map[string][]structs.Comment, error) {
	rows, err := app.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	comments := make(map[string][]structs.Comment)
	for rows.Next() {
		var c structs.Comment
		err := rows.Scan(
			&c.ID,
			&c.PostID,
			&c.AuthorID,
			&c.AuthorName,
			&c.Content,
			&c.ImagePath,
			&c.CreationDate,
		)
		if err != nil {
			return nil, err
		}
		comments[c.PostID] = append(comments[c.PostID], c)
	}
	return comments, nil
}

func (app *App) GetAllLikes() (map[string][]structs.PostLikes, error) {
	query := `SELECT userId, postId FROM post_reactions`
	return app.SelectAllLikes(query)
}

func (app *App) SelectAllLikes(query string) (map[string][]structs.PostLikes, error) {
	rows, err := app.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	likes := make(map[string][]structs.PostLikes)

	for rows.Next() {
		var l structs.PostLikes
		err := rows.Scan(
			&l.UserID,
			&l.PostID,
		)
		if err != nil {
			return nil, err
		}
		likes[l.PostID] = append(likes[l.PostID], l)
	}
	return likes, nil
}

func (app *App) GetFollowers(userID string) ([]structs.User, error) {
	query := `
        SELECT u.id, COALESCE(u.nickname, ''), u.first_name, u.last_name,COALESCE(u.avatar_path, '')
        FROM followers f
        JOIN users u ON u.id = f.follower_id
        WHERE f.following_id = ?
    `
	return app.SelectAllFollowers(query, userID)
}

func (app *App) GetFollowing(userID string) ([]structs.User, error) {
	query := `
        SELECT u.id, COALESCE(u.nickname, ''), u.first_name, u.last_name,COALESCE(u.avatar_path, '')
        FROM followers f
        JOIN users u ON u.id = f.following_id
        WHERE f.follower_id = ?
    `
	return app.SelectAllFollowers(query, userID)
}

func (app *App) SelectAllFollowers(query string, userID string) ([]structs.User, error) {
	rows, err := app.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var followers []structs.User

	for rows.Next() {
		var f structs.User
		err := rows.Scan(
			&f.Id,
			&f.Username,
			&f.Firstname,
			&f.Lastname,
			&f.Avatar,
		)
		if err != nil {
			return nil, err
		}
		followers = append(followers, f)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return followers, nil
}
