package structs

import "time"

type User struct {
	Id       int
	Username string
	LoggedIn bool
}
type Message struct {
	Id         int
	SenderId   int
	ReceiverId int
	Content    string
	Created_at time.Time
}
type Post struct {
	Id          int
	User_id     int
	Username    string
	Title       string
	Content     string
	Created_at  time.Time
	Like        int
	Dislike     int
	Category_id []string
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

type Posts struct {
	Id         int
	UserId     int
	Title      string
	Content    string
	Category   string
	Created_at time.Time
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
