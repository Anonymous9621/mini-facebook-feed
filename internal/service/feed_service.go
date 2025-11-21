package service

import (
	"errors"
	"fmt"
	"mini-facebook-feed/internal/domain"
	"time"

	"github.com/google/uuid"
)

var (
	ErrUserNotFound    = errors.New("user not found")
	ErrPostNotFound    = errors.New("post not found")
	ErrInvalidInput    = errors.New("invalid input")
	ErrAlreadyLiked    = errors.New("post already liked")
	ErrNotLiked        = errors.New("post not liked")
	ErrAlreadyFollowed = errors.New("user already followed")
	ErrNotFollowed     = errors.New("user not followed")
	ErrSelfFollow      = errors.New("cannot follow yourself")
)

// Repository interfaces - service depends on abstractions, not concrete types
// This is Dependency Inversion Principle from SOLID
type (
	UserRepo interface {
		CreateUser(user *domain.User) error
		GetUserByID(id string) (*domain.User, error)
		UserExists(id string) bool
	}

	PostRepo interface {
		CreatePost(post *domain.Post) error
		GetPostByID(id string) (*domain.Post, error)
		GetPostsByUserIDs(userIDs []string, limit, offset int) ([]*domain.Post, error)
		IncrementPostLikeCount(postID string) error
		DecrementPostLikeCount(postID string) error
		IncrementPostCommentCount(postID string) error
	}

	CommentRepo interface {
		CreateComment(comment *domain.Comment) error
		GetCommentsByPostID(postID string) ([]*domain.Comment, error)
	}

	LikeRepo interface {
		CreateLike(like *domain.Like) error
		DeleteLike(userID, postID string) error
		LikeExists(userID, postID string) bool
		GetLikesByPostIDs(postIDs []string, userID string) (map[string]bool, error)
	}

	FollowRepo interface {
		CreateFollow(follow *domain.Follow) error
		DeleteFollow(followerID, followingID string) error
		FollowExists(followerID, followingID string) bool
		GetFollowingIDs(followerID string) ([]string, error)
	}
)

// feedService is the concrete implementation
type feedService struct {
	userRepo    UserRepo
	postRepo    PostRepo
	commentRepo CommentRepo
	likeRepo    LikeRepo
	followRepo  FollowRepo
}

// NewFeedService creates a new feed service instance
// Using constructor injection for dependencies (Dependency Injection pattern)
func NewFeedService(
	userRepo UserRepo,
	postRepo PostRepo,
	commentRepo CommentRepo,
	likeRepo LikeRepo,
	followRepo FollowRepo,
) FeedService {
	return &feedService{
		userRepo:    userRepo,
		postRepo:    postRepo,
		commentRepo: commentRepo,
		likeRepo:    likeRepo,
		followRepo:  followRepo,
	}
}

// CreatePost creates a new post
func (s *feedService) CreatePost(userID, content string) (*domain.Post, error) {
	// Validation
	if content == "" {
		return nil, ErrInvalidInput
	}

	if !s.userRepo.UserExists(userID) {
		return nil, ErrUserNotFound
	}

	// Create post entity
	post := &domain.Post{
		ID:           uuid.New().String(),
		UserID:       userID,
		Content:      content,
		CreatedAt:    time.Now(),
		LikeCount:    0,
		CommentCount: 0,
	}

	if err := s.postRepo.CreatePost(post); err != nil {
		return nil, fmt.Errorf("failed to create post: %w", err)
	}

	return post, nil
}

// LikePost likes a post (idempotent if already liked)
func (s *feedService) LikePost(userID, postID string) error {
	// Validate user exists
	if !s.userRepo.UserExists(userID) {
		return ErrUserNotFound
	}

	// Validate post exists
	if _, err := s.postRepo.GetPostByID(postID); err != nil {
		return ErrPostNotFound
	}

	// Check if already liked
	if s.likeRepo.LikeExists(userID, postID) {
		return ErrAlreadyLiked
	}

	// Create like
	like := &domain.Like{
		ID:        uuid.New().String(),
		PostID:    postID,
		UserID:    userID,
		CreatedAt: time.Now(),
	}

	if err := s.likeRepo.CreateLike(like); err != nil {
		return fmt.Errorf("failed to create like: %w", err)
	}

	// Update denormalized counter for performance
	if err := s.postRepo.IncrementPostLikeCount(postID); err != nil {
		return fmt.Errorf("failed to increment like count: %w", err)
	}

	return nil
}

// UnlikePost removes a like from a post
func (s *feedService) UnlikePost(userID, postID string) error {
	// Validate user exists
	if !s.userRepo.UserExists(userID) {
		return ErrUserNotFound
	}

	// Validate post exists
	if _, err := s.postRepo.GetPostByID(postID); err != nil {
		return ErrPostNotFound
	}

	// Check if liked
	if !s.likeRepo.LikeExists(userID, postID) {
		return ErrNotLiked
	}

	// Delete like
	if err := s.likeRepo.DeleteLike(userID, postID); err != nil {
		return fmt.Errorf("failed to delete like: %w", err)
	}

	// Update denormalized counter
	if err := s.postRepo.DecrementPostLikeCount(postID); err != nil {
		return fmt.Errorf("failed to decrement like count: %w", err)
	}

	return nil
}

// CreateComment creates a comment on a post
func (s *feedService) CreateComment(userID, postID, content string) (*domain.Comment, error) {
	// Validation
	if content == "" {
		return nil, ErrInvalidInput
	}

	if !s.userRepo.UserExists(userID) {
		return nil, ErrUserNotFound
	}

	if _, err := s.postRepo.GetPostByID(postID); err != nil {
		return nil, ErrPostNotFound
	}

	// Create comment
	comment := &domain.Comment{
		ID:        uuid.New().String(),
		PostID:    postID,
		UserID:    userID,
		Content:   content,
		CreatedAt: time.Now(),
	}

	if err := s.commentRepo.CreateComment(comment); err != nil {
		return nil, fmt.Errorf("failed to create comment: %w", err)
	}

	// Update denormalized counter
	if err := s.postRepo.IncrementPostCommentCount(postID); err != nil {
		return nil, fmt.Errorf("failed to increment comment count: %w", err)
	}

	return comment, nil
}

// FollowUser creates a follow relationship
func (s *feedService) FollowUser(followerID, followingID string) error {
	// Prevent self-follow
	if followerID == followingID {
		return ErrSelfFollow
	}

	// Validate both users exist
	if !s.userRepo.UserExists(followerID) {
		return ErrUserNotFound
	}
	if !s.userRepo.UserExists(followingID) {
		return ErrUserNotFound
	}

	// Check if already following
	if s.followRepo.FollowExists(followerID, followingID) {
		return ErrAlreadyFollowed
	}

	// Create follow
	follow := &domain.Follow{
		ID:          uuid.New().String(),
		FollowerID:  followerID,
		FollowingID: followingID,
		CreatedAt:   time.Now(),
	}

	if err := s.followRepo.CreateFollow(follow); err != nil {
		return fmt.Errorf("failed to create follow: %w", err)
	}

	return nil
}

// UnfollowUser removes a follow relationship
func (s *feedService) UnfollowUser(followerID, followingID string) error {
	// Validate both users exist
	if !s.userRepo.UserExists(followerID) {
		return ErrUserNotFound
	}
	if !s.userRepo.UserExists(followingID) {
		return ErrUserNotFound
	}

	// Check if following
	if !s.followRepo.FollowExists(followerID, followingID) {
		return ErrNotFollowed
	}

	// Delete follow
	if err := s.followRepo.DeleteFollow(followerID, followingID); err != nil {
		return fmt.Errorf("failed to delete follow: %w", err)
	}

	return nil
}

// GetFeed retrieves the feed for a user
// Feed algorithm: Posts from the user + posts from followed users, sorted newest first
func (s *feedService) GetFeed(userID string, limit, offset int) ([]*domain.FeedItem, error) {
	// Validate user exists
	if !s.userRepo.UserExists(userID) {
		return nil, ErrUserNotFound
	}

	// Get list of users to include in feed (self + followed users)
	followingIDs, err := s.followRepo.GetFollowingIDs(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get following list: %w", err)
	}

	// Always include the user's own posts
	feedUserIDs := append([]string{userID}, followingIDs...)

	// Fetch posts from these users, sorted by newest first
	posts, err := s.postRepo.GetPostsByUserIDs(feedUserIDs, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get posts: %w", err)
	}

	if len(posts) == 0 {
		return []*domain.FeedItem{}, nil
	}

	// Collect post IDs for batch operations
	postIDs := make([]string, len(posts))
	userIDs := make(map[string]bool)
	for i, post := range posts {
		postIDs[i] = post.ID
		userIDs[post.UserID] = true
	}

	// Batch fetch: Check which posts are liked by current user
	likedMap, err := s.likeRepo.GetLikesByPostIDs(postIDs, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get likes: %w", err)
	}

	// Batch fetch: Get usernames
	usernameMap := make(map[string]string)
	for uid := range userIDs {
		user, err := s.userRepo.GetUserByID(uid)
		if err == nil {
			usernameMap[uid] = user.Username
		}
	}

	// Build feed items (enriched posts)
	feedItems := make([]*domain.FeedItem, len(posts))
	for i, post := range posts {
		feedItems[i] = &domain.FeedItem{
			Post:        *post,
			Username:    usernameMap[post.UserID],
			IsLikedByMe: likedMap[post.ID],
		}
	}

	return feedItems, nil
}

func (s *feedService) GetComments(postID string) ([]*domain.Comment, error) {
	// 1. เช็คก่อนว่าโพสต์มีจริงไหม
	if _, err := s.postRepo.GetPostByID(postID); err != nil {
		return nil, ErrPostNotFound
	}

	// 2. ดึงคอมเมนต์จาก Repo
	return s.commentRepo.GetCommentsByPostID(postID)
}
