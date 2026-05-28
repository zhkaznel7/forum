package models

import "time"

type User struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Post struct {
	ID         int        `json:"id"`
	UserID     string     `json:"user_id"`
	Username   string     `json:"username"`
	Title      string     `json:"title"`
	Content    string     `json:"content"`
	CreatedAt  time.Time  `json:"created_at"`
	Categories []Category `json:"categories,omitempty"`
}

type PostLike struct {
	ID        int       `json:"id"`
	UserID    string    `json:"user_id"`
	PostID    int       `json:"post_id"`
	Type      int       `json:"type"`
	CreatedAt time.Time `json:"created_at"`
}

type Comment struct {
	ID        int       `json:"id"`
	UserID    string    `json:"user_id"`
	Username  string    `json:"username"`
	PostID    int       `json:"post_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type CommentLike struct {
	ID        int       `json:"id"`
	UserID    string    `json:"user_id"`
	CommentID int       `json:"comment_id"`
	Type      int       `json:"type"`
	CreatedAt time.Time `json:"created_at"`
}
