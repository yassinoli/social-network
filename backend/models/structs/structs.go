package structs

import (
	"database/sql"
	"time"
)

type User struct {
	Id              string         `json:"id"`
	Username        string         `json:"nickname"`
	Firstname       string         `json:"ln"`
	Lastname        string         `json:"fn"`
	Avatar          sql.NullString `json:"avatar"`
	LastMessage     string         `json:"last_message"`
	TimeOfLastMessg time.Time      `json:"time"`
	LoggedIn        bool           `json:"loggedin"`
}

type Message struct {
	Type          string          `json:"type"`
	Id            string          `json:"id"`
	Sender        User            `json:"sender"`
	Reciver       User            `json:"reciver"`
	Content       string          `json:"content"`
	Created_at    time.Time       `json:"created_at"`
	GroupRecivers map[string]User `json:"group_recivers"`
	OnlyMe        bool
}

type PostLikes struct {
	UserID string `json:"userid"`
	PostID string `json:"post_id"`
}

type Homepage struct {
	Posts      []Post                 `json:"posts"`
	Likes      map[string][]PostLikes `json:"reactionStats"`
	Comment    map[string][]Comment   `json:"comments"`

	Followers  []User                 `json:"followers"`
	Following  []User                 `json:"following"`
}

type Post struct {
	Id        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Firstname string    `json:"firstname"`
	Lastname  string    `json:"lastname"`
	Avatar    string    `json:"avatar_path"`
	Content   string    `json:"content"`
	ImagePath string    `json:"image_path"`
	Privacy   string    `json:"privacy"`
	CreatedAt time.Time `json:"created_at"`
}

type Comment struct {
	ID           string  `json:"id"`
	PostID       string  `json:"post_id"`
	AuthorID     string  `json:"author_id"`
	AuthorName   string  `json:"author_name"`
	Content      string  `json:"content"`
	ImagePath    *string `json:"image_path"`
	CreationDate string  `json:"created_at"`
}

type ApiError struct {
	Error string `json:"error"`
}

type Post_group struct {
	Id            string
	GroupId       string
	UserId        string
	Username      string
	Title         string
	Content       string
	Image         string
	Likes         int
	CommentsCount int
	IsLiked       int
	Comment       []Comment_User_group
	Timed         string
}

type Comment_User_group struct {
	CommentID int
	Username  string
	UserID    int
	Content   string
	Likes     int
	Dislikes  int
	Timed     string
	UserLiked int
}
