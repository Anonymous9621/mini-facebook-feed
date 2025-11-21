/*
package memory

import (

	"errors"
	"fmt"
	"mini-facebook-feed/internal/domain"
	"sort"
	"sync"

)

var (

	ErrNotFound      = errors.New("resource not found")
	ErrAlreadyExists = errors.New("resource already exists")

)

// MemoryStorage is a thread-safe in-memory storage implementation
// Using RWMutex for better read performance (multiple readers, single writer)

	type MemoryStorage struct {
		users    map[string]*domain.User
		posts    map[string]*domain.Post
		comments map[string]*domain.Comment
		likes    map[string]*domain.Like
		follows  map[string]*domain.Follow

		// Indexes for faster lookups - trade-off: memory for speed
		likesByUserPost   map[string]bool // "userID:postID" -> true
		followsByUserPair map[string]bool // "followerID:followingID" -> true
		commentsByPost    map[string][]string // postID -> []commentID

		mu sync.RWMutex // Protects all maps above
	}

// NewMemoryStorage creates a new in-memory storage instance

	func NewMemoryStorage() *MemoryStorage {
		return &MemoryStorage{
			users:             make(map[string]*domain.User),
			posts:             make(map[string]*domain.Post),
			comments:          make(map[string]*domain.Comment),
			likes:             make(map[string]*domain.Like),
			follows:           make(map[string]*domain.Follow),
			likesByUserPost:   make(map[string]bool),
			followsByUserPair: make(map[string]bool),
			commentsByPost:    make(map[string][]string),
		}
	}

// --- User Repository Implementation ---

	func (m *MemoryStorage) CreateUser(user *domain.User) error {
		m.mu.Lock()
		defer m.mu.Unlock()

		if _, exists := m.users[user.ID]; exists {
			return ErrAlreadyExists
		}
		m.users[user.ID] = user
		return nil
	}

	func (m *MemoryStorage) GetUserByID(id string) (*domain.User, error) {
		m.mu.RLock()
		defer m.mu.RUnlock()

		user, exists := m.users[id]
		if !exists {
			return nil, ErrNotFound
		}
		return user, nil
	}

	func (m *MemoryStorage) UserExists(id string) bool {
		m.mu.RLock()
		defer m.mu.RUnlock()
		_, exists := m.users[id]
		return exists
	}

// --- Post Repository Implementation ---

	func (m *MemoryStorage) CreatePost(post *domain.Post) error {
		m.mu.Lock()
		defer m.mu.Unlock()

		if _, exists := m.posts[post.ID]; exists {
			return ErrAlreadyExists
		}
		m.posts[post.ID] = post
		return nil
	}

	func (m *MemoryStorage) GetPostByID(id string) (*domain.Post, error) {
		m.mu.RLock()
		defer m.mu.RUnlock()

		post, exists := m.posts[id]
		if !exists {
			return nil, ErrNotFound
		}
		return post, nil
	}

// GetPostsByUserIDs retrieves posts from multiple users, sorted by newest first
// This is the core query for the feed feature

	func (m *MemoryStorage) GetPostsByUserIDs(userIDs []string, limit, offset int) ([]*domain.Post, error) {
		m.mu.RLock()
		defer m.mu.RUnlock()

		// Convert userIDs to a map for O(1) lookup
		userIDMap := make(map[string]bool)
		for _, uid := range userIDs {
			userIDMap[uid] = true
		}

		// Collect all posts from the specified users
		var posts []*domain.Post
		for _, post := range m.posts {
			if userIDMap[post.UserID] {
				posts = append(posts, post)
			}
		}

		// Sort by CreatedAt descending (newest first)
		sort.Slice(posts, func(i, j int) bool {
			return posts[i].CreatedAt.After(posts[j].CreatedAt)
		})

		// Apply pagination
		if offset >= len(posts) {
			return []*domain.Post{}, nil
		}

		end := offset + limit
		if end > len(posts) {
			end = len(posts)
		}

		return posts[offset:end], nil
	}

	func (m *MemoryStorage) IncrementPostLikeCount(postID string) error {
		m.mu.Lock()
		defer m.mu.Unlock()

		post, exists := m.posts[postID]
		if !exists {
			return ErrNotFound
		}
		post.LikeCount++
		return nil
	}

	func (m *MemoryStorage) DecrementPostLikeCount(postID string) error {
		m.mu.Lock()
		defer m.mu.Unlock()

		post, exists := m.posts[postID]
		if !exists {
			return ErrNotFound
		}
		if post.LikeCount > 0 {
			post.LikeCount--
		}
		return nil
	}

	func (m *MemoryStorage) IncrementPostCommentCount(postID string) error {
		m.mu.Lock()
		defer m.mu.Unlock()

		post, exists := m.posts[postID]
		if !exists {
			return ErrNotFound
		}
		post.CommentCount++
		return nil
	}

// --- Comment Repository Implementation ---

	func (m *MemoryStorage) CreateComment(comment *domain.Comment) error {
		m.mu.Lock()
		defer m.mu.Unlock()

		if _, exists := m.comments[comment.ID]; exists {
			return ErrAlreadyExists
		}
		m.comments[comment.ID] = comment
		m.commentsByPost[comment.PostID] = append(m.commentsByPost[comment.PostID], comment.ID)
		return nil
	}

	func (m *MemoryStorage) GetCommentsByPostID(postID string) ([]*domain.Comment, error) {
		m.mu.RLock()
		defer m.mu.RUnlock()

		commentIDs := m.commentsByPost[postID]
		comments := make([]*domain.Comment, 0, len(commentIDs))

		for _, cid := range commentIDs {
			if comment, exists := m.comments[cid]; exists {
				comments = append(comments, comment)
			}
		}

		return comments, nil
	}

// --- Like Repository Implementation ---

	func (m *MemoryStorage) CreateLike(like *domain.Like) error {
		m.mu.Lock()
		defer m.mu.Unlock()

		key := fmt.Sprintf("%s:%s", like.UserID, like.PostID)
		if m.likesByUserPost[key] {
			return ErrAlreadyExists
		}

		m.likes[like.ID] = like
		m.likesByUserPost[key] = true
		return nil
	}

	func (m *MemoryStorage) DeleteLike(userID, postID string) error {
		m.mu.Lock()
		defer m.mu.Unlock()

		key := fmt.Sprintf("%s:%s", userID, postID)
		if !m.likesByUserPost[key] {
			return ErrNotFound
		}

		// Find and delete the like
		for id, like := range m.likes {
			if like.UserID == userID && like.PostID == postID {
				delete(m.likes, id)
				delete(m.likesByUserPost, key)
				return nil
			}
		}

		return ErrNotFound
	}

	func (m *MemoryStorage) LikeExists(userID, postID string) bool {
		m.mu.RLock()
		defer m.mu.RUnlock()

		key := fmt.Sprintf("%s:%s", userID, postID)
		return m.likesByUserPost[key]
	}

// GetLikesByPostIDs returns a map of postID -> isLikedByUser
// Used to efficiently check if the current user liked multiple posts (for feed)

	func (m *MemoryStorage) GetLikesByPostIDs(postIDs []string, userID string) (map[string]bool, error) {
		m.mu.RLock()
		defer m.mu.RUnlock()

		result := make(map[string]bool)
		for _, postID := range postIDs {
			key := fmt.Sprintf("%s:%s", userID, postID)
			result[postID] = m.likesByUserPost[key]
		}

		return result, nil
	}

// --- Follow Repository Implementation ---

	func (m *MemoryStorage) CreateFollow(follow *domain.Follow) error {
		m.mu.Lock()
		defer m.mu.Unlock()

		key := fmt.Sprintf("%s:%s", follow.FollowerID, follow.FollowingID)
		if m.followsByUserPair[key] {
			return ErrAlreadyExists
		}

		m.follows[follow.ID] = follow
		m.followsByUserPair[key] = true
		return nil
	}

	func (m *MemoryStorage) DeleteFollow(followerID, followingID string) error {
		m.mu.Lock()
		defer m.mu.Unlock()

		key := fmt.Sprintf("%s:%s", followerID, followingID)
		if !m.followsByUserPair[key] {
			return ErrNotFound
		}

		// Find and delete the follow
		for id, follow := range m.follows {
			if follow.FollowerID == followerID && follow.FollowingID == followingID {
				delete(m.follows, id)
				delete(m.followsByUserPair, key)
				return nil
			}
		}

		return ErrNotFound
	}

	func (m *MemoryStorage) FollowExists(followerID, followingID string) bool {
		m.mu.RLock()
		defer m.mu.RUnlock()

		key := fmt.Sprintf("%s:%s", followerID, followingID)
		return m.followsByUserPair[key]
	}

// GetFollowingIDs returns all user IDs that the follower is following
// Critical for building the feed query

	func (m *MemoryStorage) GetFollowingIDs(followerID string) ([]string, error) {
		m.mu.RLock()
		defer m.mu.RUnlock()

		var followingIDs []string
		for _, follow := range m.follows {
			if follow.FollowerID == followerID {
				followingIDs = append(followingIDs, follow.FollowingID)
			}
		}

		return followingIDs, nil
	}
*/
package memory

import (
	"errors"
	"mini-facebook-feed/internal/domain"
	"sync"
)

type memoryRepository struct {
	users    map[string]*domain.User
	posts    map[string]*domain.Post
	comments map[string][]*domain.Comment
	likes    map[string]map[string]bool // postID -> userID -> bool
	follows  map[string]map[string]bool // followerID -> followingID -> bool
	mu       sync.RWMutex
}

// NewMemoryRepository สร้างตัวเก็บข้อมูลในแรม
func NewMemoryRepository() *memoryRepository {
	return &memoryRepository{
		users:    make(map[string]*domain.User),
		posts:    make(map[string]*domain.Post),
		comments: make(map[string][]*domain.Comment),
		likes:    make(map[string]map[string]bool),
		follows:  make(map[string]map[string]bool),
	}
}

// --- User Operations ---

func (r *memoryRepository) CreateUser(user *domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.users[user.ID]; exists {
		return errors.New("user already exists")
	}
	r.users[user.ID] = user
	return nil
}

func (r *memoryRepository) GetUserByID(id string) (*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	user, exists := r.users[id]
	if !exists {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (r *memoryRepository) UserExists(id string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, exists := r.users[id]
	return exists
}

// --- Post Operations ---

func (r *memoryRepository) CreatePost(post *domain.Post) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.posts[post.ID] = post
	return nil
}

func (r *memoryRepository) GetPostByID(id string) (*domain.Post, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	post, exists := r.posts[id]
	if !exists {
		return nil, errors.New("post not found")
	}
	return post, nil
}

func (r *memoryRepository) GetPostsByUserIDs(userIDs []string, limit, offset int) ([]*domain.Post, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*domain.Post
	targetUsers := make(map[string]bool)
	for _, uid := range userIDs {
		targetUsers[uid] = true
	}

	// 1. Filter Posts
	for _, post := range r.posts {
		if targetUsers[post.UserID] {
			p := *post // Copy value
			result = append(result, &p)
		}
	}

	// 2. Sort (Newest first) - ใช้ Bubble sort ง่ายๆ หรือ sort package
	// เพื่อความง่ายใน in-memory เราจะไม่ซีเรียสเรื่อง sort performance มาก
	// แต่ถ้าจะให้ถูกต้อง ต้อง sort ตาม CreatedAt
	for i := 0; i < len(result); i++ {
		for j := i + 1; j < len(result); j++ {
			if result[i].CreatedAt.Before(result[j].CreatedAt) {
				result[i], result[j] = result[j], result[i]
			}
		}
	}

	// 3. Pagination
	if offset >= len(result) {
		return []*domain.Post{}, nil
	}
	end := offset + limit
	if end > len(result) {
		end = len(result)
	}

	return result[offset:end], nil
}

func (r *memoryRepository) IncrementPostLikeCount(postID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if post, exists := r.posts[postID]; exists {
		post.LikeCount++
	}
	return nil
}

func (r *memoryRepository) DecrementPostLikeCount(postID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if post, exists := r.posts[postID]; exists && post.LikeCount > 0 {
		post.LikeCount--
	}
	return nil
}

func (r *memoryRepository) IncrementPostCommentCount(postID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if post, exists := r.posts[postID]; exists {
		post.CommentCount++
	}
	return nil
}

// --- Comment Operations ---

func (r *memoryRepository) CreateComment(comment *domain.Comment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.comments[comment.PostID] = append(r.comments[comment.PostID], comment)
	return nil
}

func (r *memoryRepository) GetCommentsByPostID(postID string) ([]*domain.Comment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.comments[postID], nil
}

// --- Like Operations ---

func (r *memoryRepository) CreateLike(like *domain.Like) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.likes[like.PostID] == nil {
		r.likes[like.PostID] = make(map[string]bool)
	}
	r.likes[like.PostID][like.UserID] = true
	return nil
}

func (r *memoryRepository) DeleteLike(userID, postID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.likes[postID] != nil {
		delete(r.likes[postID], userID)
	}
	return nil
}

func (r *memoryRepository) LikeExists(userID, postID string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.likes[postID] == nil {
		return false
	}
	return r.likes[postID][userID]
}

func (r *memoryRepository) GetLikesByPostIDs(postIDs []string, userID string) (map[string]bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make(map[string]bool)
	for _, pid := range postIDs {
		liked := false
		if r.likes[pid] != nil {
			liked = r.likes[pid][userID]
		}
		result[pid] = liked
	}
	return result, nil
}

// --- Follow Operations ---

func (r *memoryRepository) CreateFollow(follow *domain.Follow) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.follows[follow.FollowerID] == nil {
		r.follows[follow.FollowerID] = make(map[string]bool)
	}
	r.follows[follow.FollowerID][follow.FollowingID] = true
	return nil
}

func (r *memoryRepository) DeleteFollow(followerID, followingID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.follows[followerID] != nil {
		delete(r.follows[followerID], followingID)
	}
	return nil
}

func (r *memoryRepository) FollowExists(followerID, followingID string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.follows[followerID] == nil {
		return false
	}
	return r.follows[followerID][followingID]
}

func (r *memoryRepository) GetFollowingIDs(followerID string) ([]string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var ids []string
	if r.follows[followerID] != nil {
		for id := range r.follows[followerID] {
			ids = append(ids, id)
		}
	}
	return ids, nil
}
