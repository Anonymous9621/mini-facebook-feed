package domain

import "time"

// User represents a user in the system
// In a real system, this would include email, password hash, etc.
type User struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
}

// Post represents a user's post
type Post struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id"`
	Content      string    `json:"content"`
	CreatedAt    time.Time `json:"created_at"`
	LikeCount    int       `json:"like_count"`    // Denormalized for performance
	CommentCount int       `json:"comment_count"` // Denormalized for performance
}

// Comment represents a comment on a post
type Comment struct {
	ID        string    `json:"id"`
	PostID    string    `json:"post_id"`
	UserID    string    `json:"user_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// Like represents a like on a post
// Using composite key (UserID + PostID) to prevent duplicate likes
type Like struct {
	ID        string    `json:"id"`
	PostID    string    `json:"post_id"`
	UserID    string    `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
}

// Follow represents a follow relationship
// FollowerID follows FollowingID
type Follow struct {
	ID          string    `json:"id"`
	FollowerID  string    `json:"follower_id"`  // User who follows
	FollowingID string    `json:"following_id"` // User being followed
	CreatedAt   time.Time `json:"created_at"`
}

// FeedItem represents an enriched post for feed display
// This is a DTO (Data Transfer Object) not a domain entity
type FeedItem struct {
	Post
	Username    string `json:"username"`
	IsLikedByMe bool   `json:"is_liked_by_me"`
}
