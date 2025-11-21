package service

import "mini-facebook-feed/internal/domain"

// FeedService defines the business logic interface
// Separating interface from implementation allows for easy testing and multiple implementations
type FeedService interface {
	// Post operations
	CreatePost(userID, content string) (*domain.Post, error)

	// Like operations
	LikePost(userID, postID string) error
	UnlikePost(userID, postID string) error

	// Comment operations
	CreateComment(userID, postID, content string) (*domain.Comment, error)

	// Follow operations
	FollowUser(followerID, followingID string) error
	UnfollowUser(followerID, followingID string) error

	// Feed operations
	GetFeed(userID string, limit, offset int) ([]*domain.FeedItem, error)

	GetComments(postID string) ([]*domain.Comment, error)
}
