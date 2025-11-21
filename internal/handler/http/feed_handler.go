package http

import (
	"mini-facebook-feed/internal/middleware"
	"mini-facebook-feed/internal/service"
	"mini-facebook-feed/pkg/response"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// FeedHandler handles HTTP requests for the feed API
type FeedHandler struct {
	feedService service.FeedService
}

// NewFeedHandler creates a new feed handler
func NewFeedHandler(feedService service.FeedService) *FeedHandler {
	return &FeedHandler{
		feedService: feedService,
	}
}

// Request/Response DTOs
type CreatePostRequest struct {
	Content string `json:"content" example:"Hello World! This is my first post."`
}

type LikeRequest struct {
	PostID string `json:"post_id" example:"550e8400-e29b-41d4-a716-446655440000"`
}

type CommentRequest struct {
	PostID  string `json:"post_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Content string `json:"content" example:"Great post!"`
}

type FollowRequest struct {
	FollowingID string `json:"following_id" example:"user-123"`
}

// CreatePost godoc
// @Summary Create a new post
// @Description Create a new post with the provided content
// @Tags Posts
// @Accept json
// @Produce json
// @Param X-User-ID header string true "User ID"
// @Param request body CreatePostRequest true "Post content"
// @Success 201 {object} response.Response{data=domain.Post}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/posts [post]
func (h *FeedHandler) CreatePost(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)

	var req CreatePostRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if req.Content == "" {
		return response.BadRequest(c, "Content is required")
	}

	post, err := h.feedService.CreatePost(userID, req.Content)
	if err != nil {
		switch err {
		case service.ErrUserNotFound:
			return response.NotFound(c, "User not found")
		case service.ErrInvalidInput:
			return response.BadRequest(c, "Invalid input")
		default:
			return response.InternalServerError(c, "Failed to create post")
		}
	}

	return response.Created(c, post)
}

// LikePost godoc
// @Summary Like a post
// @Description Like a post by its ID
// @Tags Likes
// @Accept json
// @Produce json
// @Param X-User-ID header string true "User ID"
// @Param request body LikeRequest true "Post ID to like"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/v1/likes [post]
func (h *FeedHandler) LikePost(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)

	var req LikeRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if req.PostID == "" {
		return response.BadRequest(c, "Post ID is required")
	}

	err := h.feedService.LikePost(userID, req.PostID)
	if err != nil {
		switch err {
		case service.ErrPostNotFound:
			return response.NotFound(c, "Post not found")
		case service.ErrAlreadyLiked:
			return response.Conflict(c, "Post already liked")
		case service.ErrUserNotFound:
			return response.NotFound(c, "User not found")
		default:
			return response.InternalServerError(c, "Failed to like post")
		}
	}

	return response.Success(c, fiber.Map{"message": "Post liked successfully"})
}

// UnlikePost godoc
// @Summary Unlike a post
// @Description Remove a like from a post
// @Tags Likes
// @Accept json
// @Produce json
// @Param X-User-ID header string true "User ID"
// @Param post_id path string true "Post ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/v1/likes/{post_id} [delete]
func (h *FeedHandler) UnlikePost(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	postID := c.Params("post_id")

	if postID == "" {
		return response.BadRequest(c, "Post ID is required")
	}

	err := h.feedService.UnlikePost(userID, postID)
	if err != nil {
		switch err {
		case service.ErrPostNotFound:
			return response.NotFound(c, "Post not found")
		case service.ErrNotLiked:
			return response.BadRequest(c, "Post not liked")
		case service.ErrUserNotFound:
			return response.NotFound(c, "User not found")
		default:
			return response.InternalServerError(c, "Failed to unlike post")
		}
	}

	return response.Success(c, fiber.Map{"message": "Post unliked successfully"})
}

// CreateComment godoc
// @Summary Create a comment on a post
// @Description Add a comment to a specific post
// @Tags Comments
// @Accept json
// @Produce json
// @Param X-User-ID header string true "User ID"
// @Param request body CommentRequest true "Comment details"
// @Success 201 {object} response.Response{data=domain.Comment}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/v1/comments [post]
func (h *FeedHandler) CreateComment(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)

	var req CommentRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if req.PostID == "" || req.Content == "" {
		return response.BadRequest(c, "Post ID and content are required")
	}

	comment, err := h.feedService.CreateComment(userID, req.PostID, req.Content)
	if err != nil {
		switch err {
		case service.ErrPostNotFound:
			return response.NotFound(c, "Post not found")
		case service.ErrUserNotFound:
			return response.NotFound(c, "User not found")
		case service.ErrInvalidInput:
			return response.BadRequest(c, "Invalid input")
		default:
			return response.InternalServerError(c, "Failed to create comment")
		}
	}

	return response.Created(c, comment)
}

// FollowUser godoc
// @Summary Follow a user
// @Description Follow another user to see their posts in your feed
// @Tags Follows
// @Accept json
// @Produce json
// @Param X-User-ID header string true "User ID"
// @Param request body FollowRequest true "User ID to follow"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/v1/follows [post]
func (h *FeedHandler) FollowUser(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)

	var req FollowRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if req.FollowingID == "" {
		return response.BadRequest(c, "Following ID is required")
	}

	err := h.feedService.FollowUser(userID, req.FollowingID)
	if err != nil {
		switch err {
		case service.ErrUserNotFound:
			return response.NotFound(c, "User not found")
		case service.ErrAlreadyFollowed:
			return response.Conflict(c, "Already following this user")
		case service.ErrSelfFollow:
			return response.BadRequest(c, "Cannot follow yourself")
		default:
			return response.InternalServerError(c, "Failed to follow user")
		}
	}

	return response.Success(c, fiber.Map{"message": "User followed successfully"})
}

// UnfollowUser godoc
// @Summary Unfollow a user
// @Description Stop following a user
// @Tags Follows
// @Accept json
// @Produce json
// @Param X-User-ID header string true "User ID"
// @Param user_id path string true "User ID to unfollow"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/v1/follows/{user_id} [delete]
func (h *FeedHandler) UnfollowUser(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	followingID := c.Params("user_id")

	if followingID == "" {
		return response.BadRequest(c, "User ID is required")
	}

	err := h.feedService.UnfollowUser(userID, followingID)
	if err != nil {
		switch err {
		case service.ErrUserNotFound:
			return response.NotFound(c, "User not found")
		case service.ErrNotFollowed:
			return response.BadRequest(c, "Not following this user")
		default:
			return response.InternalServerError(c, "Failed to unfollow user")
		}
	}

	return response.Success(c, fiber.Map{"message": "User unfollowed successfully"})
}

// GetFeed godoc
// @Summary Get user feed
// @Description Retrieve posts from the user and followed users, sorted by newest first
// @Tags Feed
// @Produce json
// @Param X-User-ID header string true "User ID"
// @Param limit query int false "Number of posts to return" default(20)
// @Param offset query int false "Number of posts to skip" default(0)
// @Success 200 {object} response.Response{data=[]domain.FeedItem}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/v1/feed [get]
func (h *FeedHandler) GetFeed(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)

	// Parse pagination parameters with defaults
	limit, err := strconv.Atoi(c.Query("limit", "20"))
	if err != nil || limit < 1 || limit > 100 {
		limit = 20
	}

	offset, err := strconv.Atoi(c.Query("offset", "0"))
	if err != nil || offset < 0 {
		offset = 0
	}

	feedItems, err := h.feedService.GetFeed(userID, limit, offset)
	if err != nil {
		switch err {
		case service.ErrUserNotFound:
			return response.NotFound(c, "User not found")
		default:
			return response.InternalServerError(c, "Failed to retrieve feed")
		}
	}

	return response.Success(c, fiber.Map{
		"posts":  feedItems,
		"limit":  limit,
		"offset": offset,
		"count":  len(feedItems),
	})
}

// GetComments godoc
// @Summary Get comments for a post
// @Description Retrieve all comments for a specific post
// @Tags Comments
// @Produce json
// @Param X-User-ID header string true "User ID"
// @Param post_id path string true "Post ID"
// @Success 200 {object} response.Response{data=[]domain.Comment}
// @Failure 404 {object} response.Response
// @Router /api/v1/posts/{post_id}/comments [get]
func (h *FeedHandler) GetComments(c *fiber.Ctx) error {
	postID := c.Params("post_id")

	if postID == "" {
		return response.BadRequest(c, "Post ID is required")
	}

	comments, err := h.feedService.GetComments(postID)
	if err != nil {
		// เช็ค Error ว่าเป็นเพราะหาโพสต์ไม่เจอ หรือระบบพัง
		// หมายเหตุ: ต้องแน่ใจว่าใน service package ประกาศ ErrPostNotFound ไว้แล้ว
		if err.Error() == "post not found" {
			return response.NotFound(c, "Post not found")
		}
		return response.InternalServerError(c, "Failed to retrieve comments")
	}

	return response.Success(c, comments)
}
