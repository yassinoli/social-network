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
	Posts   []Post                 `json:"posts"`
	Likes   map[string][]PostLikes `json:"reactionStats"`
	Comment map[string][]Comment   `json:"comments"`

	Followers []User `json:"followers"`
	Following []User `json:"following"`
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
	AvatarPath   *string `json:"avatar_path"`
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
type ReactionCount struct {
	Type  string `json:"type"`
	Count int    `json:"count"`
}

type GroupCommentResponse struct {
	ID            string          `json:"id"`
	PostID        string          `json:"postId"`
	GroupID       string          `json:"groupId"`
	UserID        string          `json:"userId"`
	Username      string          `json:"username"`
	Content       string          `json:"content"`
	CreatedAt     string          `json:"createdAt"`
	Reactions     []ReactionCount `json:"reactions"`
	ReactionCount int             `json:"reactionCount"`
	UserReaction  string          `json:"userReaction"`
}

type GroupPostResponseWithMeta struct {
	ID            string                 `json:"id"`
	GroupID       string                 `json:"groupId"`
	UserID        string                 `json:"userId"`
	Username      string                 `json:"username"`
	Title         string                 `json:"title"`
	Content       string                 `json:"content"`
	Image         string                 `json:"image"`
	CreatedAt     string                 `json:"createdAt"`
	Reactions     []ReactionCount        `json:"reactions"`
	ReactionCount int                    `json:"reactionCount"`
	UserReaction  string                 `json:"userReaction"`
	Likes         int                    `json:"likes"`
	CommentsCount int                    `json:"commentsCount"`
	Comments      []GroupCommentResponse `json:"comments"`
}

type Group struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Members     int    `json:"members"`
	Type        string `json:"type"`
}

type GroupDetail struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Members     int    `json:"members"`
	Type        string `json:"type"`
	IsMember    bool   `json:"isMember"`
	IsRequested bool   `json:"isRequested"`
	UserRole    string `json:"userRole"`
	Requesting  bool   `json:"requesting"`
}

type GroupPostResponse struct {
	ID        string `json:"id"`
	GroupID   string `json:"groupId"`
	UserID    string `json:"userId"`
	Username  string `json:"username"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Image     string `json:"image"`
	CreatedAt string `json:"createdAt"`
}

type GroupJoinRequestItem struct {
	UserID      string `json:"userId"`
	FirstName   string `json:"first_name"`
	Avatar      string `json:"avatar"`
	RequestedAt string `json:"requestedAt"`
}

type GroupInviteCandidate struct {
	UserID    string `json:"userId"`
	FirstName string `json:"first_name"`
	Avatar    string `json:"avatar"`
}

type FollowRequestNotification struct {
	UserID    string `json:"userId"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Avatar    string `json:"avatar"`
	CreatedAt string `json:"createdAt"`
}

type GroupInvitationNotification struct {
	GroupID       string `json:"groupId"`
	GroupName     string `json:"groupName"`
	InviterID     string `json:"inviterId"`
	InviterName   string `json:"inviterName"`
	InviterAvatar string `json:"inviterAvatar"`
	CreatedAt     string `json:"createdAt"`
}

// GroupJoinRequestNotification is for group admins: a user requested to join their group.
type GroupJoinRequestNotification struct {
	GroupID   string `json:"groupId"`
	GroupName string `json:"groupName"`
	UserID    string `json:"userId"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Avatar    string `json:"avatar"`
	CreatedAt string `json:"createdAt"`
}

// GroupNewEventNotification is for members when someone else creates an event in their group.
type GroupNewEventNotification struct {
	EventID     string `json:"eventId"`
	GroupID     string `json:"groupId"`
	GroupName   string `json:"groupName"`
	EventTitle  string `json:"eventTitle"`
	EventDate   string `json:"eventDate"`
	CreatorName string `json:"creatorName"`
	CreatedAt   string `json:"createdAt"`
}

type NotificationResponse struct {
	FollowRequests    []FollowRequestNotification    `json:"followRequests"`
	GroupInvitations  []GroupInvitationNotification  `json:"groupInvitations"`
	GroupJoinRequests []GroupJoinRequestNotification `json:"groupJoinRequests"`
	GroupNewEvents    []GroupNewEventNotification    `json:"groupNewEvents"`
	Count             int                            `json:"count"`
}

type ProfileStats struct {
	Posts     int `json:"posts"`
	Followers int `json:"followers"`
	Following int `json:"following"`
}

type ProfileResponse struct {
	ID                   string       `json:"id"`
	FirstName            string       `json:"first_name"`
	LastName             string       `json:"last_name"`
	Email                string       `json:"email"`
	DateOfBirth          string       `json:"date_of_birth"`
	AvatarPath           string       `json:"avatar_path"`
	Nickname             string       `json:"nickname"`
	AboutMe              string       `json:"about_me"`
	IsPrivate            bool         `json:"is_private"`
	IsMe                 bool         `json:"is_me"`
	IsFollowing          bool         `json:"is_following"`
	FollowRequestPending bool         `json:"follow_request_pending"`
	CanViewPosts         bool         `json:"can_view_posts"`
	CanViewFollowers     bool         `json:"can_view_followers"`
	CanViewFollowing     bool         `json:"can_view_following"`
	Stats                ProfileStats `json:"stats"`
}

type ProfileUser struct {
	ID          string
	FirstName   string
	LastName    string
	Email       string
	DateOfBirth string
	AvatarPath  sql.NullString
	Nickname    sql.NullString
	AboutMe     sql.NullString
	IsPrivate   bool
}

type ProfileListUser struct {
	ID         string `json:"id"`
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	Nickname   string `json:"nickname"`
	AvatarPath string `json:"avatar_path"`
}

type ProfilePost struct {
	ID        string `json:"id"`
	Content   string `json:"content"`
	ImagePath string `json:"image_path"`
	Privacy   string `json:"privacy"`
	CreatedAt string `json:"created_at"`
}
type Tstruct struct {
	Id              string
	TimeLastmessage time.Time
}
type ResponseMessage struct {
	Messages []Message `json:"messages"`
	User     User      `json:"user"`
}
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