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
	// Logedusers           []int                        `json:"logedusers"`
	Posts   []Post                 `json:"posts"`
	Likes   map[string][]PostLikes `json:"reactionStats"`
	Comment map[string][]Comment   `json:"comments"`
	// IsLogin              IsLogin                      `json:"isLogin"`
	// UserReactions        map[int]int                  `json:"userReactions"`
	// ConnectUserName      string                       `json:"connectUserName"`
	// CommentReactionStats map[int]CommentReactionStats `json:"commentReactionStats"`
	// UserCommentReactions map[int]int                  `json:"userCommentReactions"`
	// AllUsers             []Userinfo                   `json:"allUsers"`
}

type Post struct {
	Id        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Username  string    `json:"username"`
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

type UserInformation struct {
	Username  string
	Email     string
	Password  string
	Firstname string
	Lastname  string
	Age       string
	Gender    string
}

type Categories struct {
	Id        int
	Categorie string
}

type ErrorPageData struct {
	LoggedIn   bool
	Username   string
	StatusCode int
	Details    string
}

type Posts_User struct {
	Id           int
	UserId       int
	Username     string
	Title        string
	Content      string
	Category     []string
	PostLikes    int
	PostDislike  int
	CountComment int
	Created_at   time.Time
	PostNumber   int
	IsLiked      bool
	IsDisliked   bool
}

type UserLogInInfo struct {
	LoggedIn bool
	Username string
	UserID   int
}

type Comment_User struct {
	CommentID    int
	Username     string
	UserID       int
	Content      string
	Likes        int
	Dislikes     int
	Timed        string
	UserLiked    bool
	UserDisLiked bool
}

type Post_User_Comment struct {
	UserID         int
	ClientUsername string
	PostID         int
	Username       string
	Title          string
	Content        string
	Likes          int
	DisLikes       int
	CommentCount   int
	CreatedAt      string
	Comments       []Comment_User
	LoggedIn       bool
	Categories     []string
	UserLiked      bool
	UserDisLiked   bool
	CommentStatus  string
}
type HomeResponse struct {
	User        UserLogInInfo `json:"user"`
	Cat         string        `json:"cat"`
	Posts       []Posts_User  `json:"posts"`
	PostsNumber int           `json:"postsNumber"`
}
type CreatePostRequest struct {
	Title      string   `json:"title"`
	Content    string   `json:"content"`
	Categories []string `json:"categories"`
}

type CreatePostSuccess struct {
	Message string `json:"message"`
	PostID  int64  `json:"postId"`
}
type RegisterRequest struct {
	Email           string `json:"email"`
	Username        string `json:"username"`
	Password        string `json:"password"`
	PasswordConfirm string `json:"passwordConfirm"`
	Firstname       string `json:"firstname"`
	Lastname        string `json:"lastname"`
	Age             string `json:"age"`
	Gender          string `json:"gender"`
}

type ApiError struct {
	Error string `json:"error"`
}

type Posts struct {
	Id         int
	UserId     int
	Title      string
	Content    string
	Category   string
	Created_at time.Time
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
