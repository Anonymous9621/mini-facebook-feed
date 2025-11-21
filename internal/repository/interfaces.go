package repository

import "mini-facebook-feed/internal/domain"

// UserRepository defines the contract for user data operations
// Interface allows easy switching from in-memory to SQL/NoSQL later
type UserRepository interface {
	Create(user *domain.User) error
	GetByID(id string) (*domain.User, error)
	Exists(id string) bool
}

// PostRepository defines the contract for post data operations
type PostRepository interface {
	Create(post *domain.Post) error
	GetByID(id string) (*domain.Post, error)
	GetByUserIDs(userIDs []string, limit, offset int) ([]*domain.Post, error)
	IncrementLikeCount(postID string) error
	DecrementLikeCount(postID string) error
	IncrementCommentCount(postID string) error
}

// CommentRepository defines the contract for comment data operations
type CommentRepository interface {
	Create(comment *domain.Comment) error
	GetByPostID(postID string) ([]*domain.Comment, error)
}

// LikeRepository defines the contract for like data operations
type LikeRepository interface {
	Create(like *domain.Like) error
	Delete(userID, postID string) error
	Exists(userID, postID string) bool
	GetByPostIDs(postIDs []string, userID string) (map[string]bool, error)
}

// FollowRepository defines the contract for follow relationship operations
type FollowRepository interface {
	Create(follow *domain.Follow) error
	Delete(followerID, followingID string) error
	Exists(followerID, followingID string) bool
	GetFollowingIDs(followerID string) ([]string, error)
}