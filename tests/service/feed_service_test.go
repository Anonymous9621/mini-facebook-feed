/*
package service_test

import (

	"mini-facebook-feed/internal/domain"
	"mini-facebook-feed/internal/service"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

)

// Mock implementations for testing
// Using testify/mock for clean mocking

	type MockUserRepo struct {
		mock.Mock
	}

	func (m *MockUserRepo) CreateUser(user *domain.User) error {
		args := m.Called(user)
		return args.Error(0)
	}

	func (m *MockUserRepo) GetUserByID(id string) (*domain.User, error) {
		args := m.Called(id)
		if args.Get(0) == nil {
			return nil, args.Error(1)
		}
		return args.Get(0).(*domain.User), args.Error(1)
	}

	func (m *MockUserRepo) UserExists(id string) bool {
		args := m.Called(id)
		return args.Bool(0)
	}

	type MockPostRepo struct {
		mock.Mock
	}

	func (m *MockPostRepo) CreatePost(post *domain.Post) error {
		args := m.Called(post)
		return args.Error(0)
	}

	func (m *MockPostRepo) GetPostByID(id string) (*domain.Post, error) {
		args := m.Called(id)
		if args.Get(0) == nil {
			return nil, args.Error(1)
		}
		return args.Get(0).(*domain.Post), args.Error(1)
	}

	func (m *MockPostRepo) GetPostsByUserIDs(userIDs []string, limit, offset int) ([]*domain.Post, error) {
		args := m.Called(userIDs, limit, offset)
		if args.Get(0) == nil {
			return nil, args.Error(1)
		}
		return args.Get(0).([]*domain.Post), args.Error(1)
	}

	func (m *MockPostRepo) IncrementPostLikeCount(postID string) error {
		args := m.Called(postID)
		return args.Error(0)
	}

	func (m *MockPostRepo) DecrementPostLikeCount(postID string) error {
		args := m.Called(postID)
		return args.Error(0)
	}

	func (m *MockPostRepo) IncrementPostCommentCount(postID string) error {
		args := m.Called(postID)
		return args.Error(0)
	}

	type MockCommentRepo struct {
		mock.Mock
	}

	func (m *MockCommentRepo) CreateComment(comment *domain.Comment) error {
		args := m.Called(comment)
		return args.Error(0)
	}

	func (m *MockCommentRepo) GetCommentsByPostID(postID string) ([]*domain.Comment, error) {
		args := m.Called(postID)
		return args.Get(0).([]*domain.Comment), args.Error(1)
	}

	type MockLikeRepo struct {
		mock.Mock
	}

	func (m *MockLikeRepo) CreateLike(like *domain.Like) error {
		args := m.Called(like)
		return args.Error(0)
	}

	func (m *MockLikeRepo) DeleteLike(userID, postID string) error {
		args := m.Called(userID, postID)
		return args.Error(0)
	}

	func (m *MockLikeRepo) LikeExists(userID, postID string) bool {
		args := m.Called(userID, postID)
		return args.Bool(0)
	}

	func (m *MockLikeRepo) GetLikesByPostIDs(postIDs []string, userID string) (map[string]bool, error) {
		args := m.Called(postIDs, userID)
		if args.Get(0) == nil {
			return nil, args.Error(1)
		}
		return args.Get(0).(map[string]bool), args.Error(1)
	}

	type MockFollowRepo struct {
		mock.Mock
	}

	func (m *MockFollowRepo) CreateFollow(follow *domain.Follow) error {
		args := m.Called(follow)
		return args.Error(0)
	}

	func (m *MockFollowRepo) DeleteFollow(followerID, followingID string) error {
		args := m.Called(followerID, followingID)
		return args.Error(0)
	}

	func (m *MockFollowRepo) FollowExists(followerID, followingID string) bool {
		args := m.Called(followerID, followingID)
		return args.Bool(0)
	}

	func (m *MockFollowRepo) GetFollowingIDs(followerID string) ([]string, error) {
		args := m.Called(followerID)
		if args.Get(0) == nil {
			return nil, args.Error(1)
		}
		return args.Get(0).([]string), args.Error(1)
	}

// Test: GetFeed should return posts from user and followed users, sorted newest first

	func TestFeedService_GetFeed_Success(t *testing.T) {
		// Arrange
		mockUserRepo := new(MockUserRepo)
		mockPostRepo := new(MockPostRepo)
		mockCommentRepo := new(MockCommentRepo)
		mockLikeRepo := new(MockLikeRepo)
		mockFollowRepo := new(MockFollowRepo)

		feedService := service.NewFeedService(
			mockUserRepo,
			mockPostRepo,
			mockCommentRepo,
			mockLikeRepo,
			mockFollowRepo,
		)

		userID := "user-1"
		followedUserIDs := []string{"user-2", "user-3"}

		// Mock data
		now := time.Now()
		posts := []*domain.Post{
			{
				ID:           "post-1",
				UserID:       "user-1",
				Content:      "My post",
				CreatedAt:    now.Add(-1 * time.Hour),
				LikeCount:    5,
				CommentCount: 2,
			},
			{
				ID:           "post-2",
				UserID:       "user-2",
				Content:      "Friend's post",
				CreatedAt:    now,
				LikeCount:    10,
				CommentCount: 3,
			},
		}

		users := map[string]*domain.User{
			"user-1": {ID: "user-1", Username: "alice"},
			"user-2": {ID: "user-2", Username: "bob"},
		}

		likeMap := map[string]bool{
			"post-1": true,
			"post-2": false,
		}

		// Setup expectations
		mockUserRepo.On("UserExists", userID).Return(true)
		mockFollowRepo.On("GetFollowingIDs", userID).Return(followedUserIDs, nil)
		mockPostRepo.On("GetPostsByUserIDs", []string{"user-1", "user-2", "user-3"}, 10, 0).Return(posts, nil)
		mockLikeRepo.On("GetLikesByPostIDs", []string{"post-1", "post-2"}, userID).Return(likeMap, nil)
		mockUserRepo.On("GetUserByID", "user-1").Return(users["user-1"], nil)
		mockUserRepo.On("GetUserByID", "user-2").Return(users["user-2"], nil)

		// Act
		feedItems, err := feedService.GetFeed(userID, 10, 0)

		// Assert
		assert.NoError(t, err)
		assert.Len(t, feedItems, 2)

		// Verify post-2 is first (newest)
		assert.Equal(t, "post-2", feedItems[0].ID)
		assert.Equal(t, "bob", feedItems[0].Username)
		assert.False(t, feedItems[0].IsLikedByMe)
		assert.Equal(t, 10, feedItems[0].LikeCount)

		// Verify post-1 is second
		assert.Equal(t, "post-1", feedItems[1].ID)
		assert.Equal(t, "alice", feedItems[1].Username)
		assert.True(t, feedItems[1].IsLikedByMe)
		assert.Equal(t, 5, feedItems[1].LikeCount)

		// Verify all mocks were called as expected
		mockUserRepo.AssertExpectations(t)
		mockPostRepo.AssertExpectations(t)
		mockLikeRepo.AssertExpectations(t)
		mockFollowRepo.AssertExpectations(t)
	}

// Test: GetFeed should return error when user doesn't exist

	func TestFeedService_GetFeed_UserNotFound(t *testing.T) {
		// Arrange
		mockUserRepo := new(MockUserRepo)
		mockPostRepo := new(MockPostRepo)
		mockCommentRepo := new(MockCommentRepo)
		mockLikeRepo := new(MockLikeRepo)
		mockFollowRepo := new(MockFollowRepo)

		feedService := service.NewFeedService(
			mockUserRepo,
			mockPostRepo,
			mockCommentRepo,
			mockLikeRepo,
			mockFollowRepo,
		)

		userID := "non-existent-user"

		// Setup expectations
		mockUserRepo.On("UserExists", userID).Return(false)

		// Act
		feedItems, err := feedService.GetFeed(userID, 10, 0)

		// Assert
		assert.Error(t, err)
		assert.Equal(t, service.ErrUserNotFound, err)
		assert.Nil(t, feedItems)

		mockUserRepo.AssertExpectations(t)
	}

// Test: LikePost should prevent duplicate likes

	func TestFeedService_LikePost_AlreadyLiked(t *testing.T) {
		// Arrange
		mockUserRepo := new(MockUserRepo)
		mockPostRepo := new(MockPostRepo)
		mockCommentRepo := new(MockCommentRepo)
		mockLikeRepo := new(MockLikeRepo)
		mockFollowRepo := new(MockFollowRepo)

		feedService := service.NewFeedService(
			mockUserRepo,
			mockPostRepo,
			mockCommentRepo,
			mockLikeRepo,
			mockFollowRepo,
		)

		userID := "user-1"
		postID := "post-1"

		post := &domain.Post{
			ID:      postID,
			UserID:  "user-2",
			Content: "Test post",
		}

		// Setup expectations
		mockUserRepo.On("UserExists", userID).Return(true)
		mockPostRepo.On("GetPostByID", postID).Return(post, nil)
		mockLikeRepo.On("LikeExists", userID, postID).Return(true)

		// Act
		err := feedService.LikePost(userID, postID)

		// Assert
		assert.Error(t, err)
		assert.Equal(t, service.ErrAlreadyLiked, err)

		mockUserRepo.AssertExpectations(t)
		mockPostRepo.AssertExpectations(t)
		mockLikeRepo.AssertExpectations(t)
	}

// Test: FollowUser should prevent self-following

	func TestFeedService_FollowUser_SelfFollow(t *testing.T) {
		// Arrange
		mockUserRepo := new(MockUserRepo)
		mockPostRepo := new(MockPostRepo)
		mockCommentRepo := new(MockCommentRepo)
		mockLikeRepo := new(MockLikeRepo)
		mockFollowRepo := new(MockFollowRepo)

		feedService := service.NewFeedService(
			mockUserRepo,
			mockPostRepo,
			mockCommentRepo,
			mockLikeRepo,
			mockFollowRepo,
		)

		userID := "user-1"

		// Act
		err := feedService.FollowUser(userID, userID)

		// Assert
		assert.Error(t, err)
		assert.Equal(t, service.ErrSelfFollow, err)

		// No repo methods should be called
		mockUserRepo.AssertNotCalled(t, "UserExists")
	}
*/
package service_test

import (
	"mini-facebook-feed/internal/domain"
	"mini-facebook-feed/internal/repository/memory"
	"mini-facebook-feed/internal/service"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestSocialNetworkFlow(t *testing.T) {
	// 1. Setup: เตรียมของ (Repo & Service)
	repo := memory.NewMemoryRepository()

	// สร้าง User ปลอมๆ เตรียมไว้ก่อน (Alice และ Bob)
	aliceID := "user_alice"
	bobID := "user_bob"
	repo.CreateUser(&domain.User{ID: aliceID, Username: "Alice", CreatedAt: time.Now()})
	repo.CreateUser(&domain.User{ID: bobID, Username: "Bob", CreatedAt: time.Now()})

	// สร้าง Service (ส่ง repo เข้าไป 5 ครั้งตามที่เราแก้กันไว้)
	svc := service.NewFeedService(repo, repo, repo, repo, repo)

	// ==========================================
	// Test Feature 1: ผู้ใช้สามารถสร้างโพสต์ (Post)
	// ==========================================
	t.Run("Create Post", func(t *testing.T) {
		post, err := svc.CreatePost(aliceID, "Hello World from Alice")

		assert.NoError(t, err)      // ต้องไม่มี error
		assert.NotNil(t, post)      // ต้องได้ post กลับมา
		assert.NotEmpty(t, post.ID) // ID ต้องถูกสร้าง
		assert.Equal(t, aliceID, post.UserID)
		assert.Equal(t, "Hello World from Alice", post.Content)
	})

	// ดึง Post ID ล่าสุดมาใช้ทดสอบต่อ
	feed, _ := svc.GetFeed(aliceID, 1, 0)
	postID := feed[0].ID

	// ==========================================
	// Test Feature 4: ผู้ใช้สามารถกดติดตาม (Follow)
	// ==========================================
	t.Run("Follow User", func(t *testing.T) {
		// ตอนแรก Bob ดู Feed ตัวเองต้องยังไม่เห็นโพสต์ Alice
		feedBefore, _ := svc.GetFeed(bobID, 10, 0)
		assert.Len(t, feedBefore, 0)

		// Bob กดติดตาม Alice
		err := svc.FollowUser(bobID, aliceID)
		assert.NoError(t, err)

		// ลอง Follow ซ้ำ ต้อง Error
		errDuplicate := svc.FollowUser(bobID, aliceID)
		assert.Error(t, errDuplicate)
		assert.Equal(t, service.ErrAlreadyFollowed, errDuplicate)
	})

	// ==========================================
	// Test Feature 5: ผู้ใช้สามารถดูฟีด (Feed)
	// ==========================================
	t.Run("Get Feed", func(t *testing.T) {
		// หลังจาก Follow แล้ว Bob ต้องเห็นโพสต์ Alice
		feed, err := svc.GetFeed(bobID, 10, 0)

		assert.NoError(t, err)
		assert.Len(t, feed, 1)                     // ต้องมี 1 โพสต์
		assert.Equal(t, "Alice", feed[0].Username) // ชื่อเจ้าของโพสต์ต้องถูก
		assert.False(t, feed[0].IsLikedByMe)       // ยังไม่ได้ไลก์
	})

	// ==========================================
	// Test Feature 2: กดไลก์ / ยกเลิกไลก์ (Like / Unlike)
	// ==========================================
	t.Run("Like and Unlike", func(t *testing.T) {
		// 1. Bob กด Like
		err := svc.LikePost(bobID, postID)
		assert.NoError(t, err)

		// เช็ค Feed ว่าสถานะ Like เปลี่ยนไหม
		feed, _ := svc.GetFeed(bobID, 10, 0)
		assert.True(t, feed[0].IsLikedByMe)

		// 2. Bob กด Unlike
		err = svc.UnlikePost(bobID, postID)
		assert.NoError(t, err)

		// เช็ค Feed อีกรอบ
		feed, _ = svc.GetFeed(bobID, 10, 0)
		assert.False(t, feed[0].IsLikedByMe)
	})

	// ==========================================
	// Test Feature 3: คอมเมนต์ใต้โพสต์ (Comment)
	// ==========================================
	t.Run("Create Comment", func(t *testing.T) {
		content := "Nice post Alice!"
		comment, err := svc.CreateComment(bobID, postID, content)

		assert.NoError(t, err)
		assert.NotNil(t, comment)
		assert.Equal(t, content, comment.Content)
		assert.Equal(t, bobID, comment.UserID)
	})
}
