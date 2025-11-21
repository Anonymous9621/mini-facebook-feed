package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

// --- 1. DATA STRUCTURES (จำลองฐานข้อมูลในหน่วยความจำ) ---

// Post represents a structure for a social media post.
type Post struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id"`
	Content      string    `json:"content"`
	CreatedAt    time.Time `json:"created_at"`
	LikeCount    int       `json:"like_count"`
	CommentCount int       `json:"comment_count"`
	IsLikedByMe  bool      `json:"is_liked_by_me"`
}

// Comment represents a structure for a comment on a post.
type Comment struct {
	ID        string    `json:"id"`
	PostID    string    `json:"post_id"`
	UserID    string    `json:"user_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// FollowRequest is used for POST /follows
type FollowRequest struct {
	FollowingID string `json:"following_id"`
}

// CreateCommentRequest ถูกปรับให้รับได้ทั้ง "content" และ "text"
type CreateCommentRequest struct {
	Content string `json:"content"`
	Text    string `json:"text"` // Fallback key เพื่อรองรับการส่งข้อมูลผิดพลาดจาก Frontend
}

// FeedResponse is the structure for the /feed endpoint.
type FeedResponse struct {
	Success bool `json:"success"`
	Data    struct {
		Posts []Post `json:"posts"`
	} `json:"data"`
}

// Global in-memory storage (protected by Mutexes for concurrency safety)
var (
	// follows stores the relationship: followerID -> {followingID: true}
	follows     = make(map[string]map[string]bool)
	followMutex = &sync.RWMutex{}

	// Mutex for protecting access to posts and comments slices
	postCommentMutex = &sync.RWMutex{}

	// Initial dummy data for posts
	posts = []Post{
		{ID: "p1", UserID: "user1", Content: "Hello Bob, this is Alice's first post! #react #golang", CreatedAt: time.Now().Add(-2 * time.Hour), LikeCount: 5, CommentCount: 2},
		{ID: "p2", UserID: "user2", Content: "Bob here! Testing the new follow system. Hope it works for Charlie and Diana too!", CreatedAt: time.Now().Add(-1 * time.Hour), LikeCount: 10, CommentCount: 0},
		{ID: "p3", UserID: "user3", Content: "Charlie's testing post.", CreatedAt: time.Now().Add(-30 * time.Minute), LikeCount: 1, CommentCount: 0},
		{ID: "p4", UserID: "user4", Content: "Diana's thoughts on the cloud API.", CreatedAt: time.Now().Add(-15 * time.Minute), LikeCount: 3, CommentCount: 1},
	}

	// Initial dummy data for comments
	comments = []Comment{
		{ID: "c1", PostID: "p1", UserID: "user2", Content: "Nice post, Alice!", CreatedAt: time.Now().Add(-90 * time.Minute)},
		{ID: "c2", PostID: "p1", UserID: "user3", Content: "I agree with Bob!", CreatedAt: time.Now().Add(-80 * time.Minute)},
		{ID: "c3", PostID: "p4", UserID: "user1", Content: "Interesting point Diana!", CreatedAt: time.Now().Add(-10 * time.Minute)},
	}
)

// --- 2. UTILITY & MIDDLEWARE ---

// getPathID is simple but often unreliable for complex routes.
func getPathID(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return ""
}

// corsMiddleware adds necessary CORS headers
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-User-ID")

		// Handle preflight requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// getUserID extracts X-User-ID from the request header
func getUserID(r *http.Request) string {
	return r.Header.Get("X-User-ID")
}

// sendJSONResponse is a utility to send JSON responses
func sendJSONResponse(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

// --- 3. HANDLERS (LOGIC สำคัญอยู่ที่นี่) ---

// followsHandler manages POST and DELETE requests for following/unfollowing.
// Endpoint: /api/v1/follows
func followsHandler(w http.ResponseWriter, r *http.Request) {
	followerID := getUserID(r)
	if followerID == "" {
		sendJSONResponse(w, http.StatusUnauthorized, map[string]string{"success": "false", "message": "X-User-ID header missing"})
		return
	}

	switch r.Method {
	case "POST":
		handleFollow(w, r, followerID)
	case "DELETE":
		handleUnfollow(w, r, followerID)
	default:
		sendJSONResponse(w, http.StatusMethodNotAllowed, nil)
	}
}

// handleFollow implements the POST /follows logic
func handleFollow(w http.ResponseWriter, r *http.Request, followerID string) {
	var req FollowRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"success": "false", "message": "Invalid request body"})
		return
	}

	followingID := req.FollowingID
	if followingID == "" {
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"success": "false", "message": "Following ID required"})
		return
	}

	followMutex.Lock()
	defer followMutex.Unlock()

	// 1. Initialize map if follower has no follows yet
	if _, ok := follows[followerID]; !ok {
		follows[followerID] = make(map[string]bool)
	}

	// 2. Check for conflict (already following)
	if follows[followerID][followingID] {
		sendJSONResponse(w, http.StatusConflict, map[string]string{"success": "true", "message": "Already following"})
		return
	}

	// 3. Perform follow
	follows[followerID][followingID] = true

	log.Printf("User %s is now following %s", followerID, followingID)
	sendJSONResponse(w, http.StatusOK, map[string]string{"success": "true", "message": "Follow successful"})
}

// handleUnfollow implements the DELETE /follows/{id} logic
func handleUnfollow(w http.ResponseWriter, r *http.Request, followerID string) {
	// Extract the ID of the user to unfollow from the URL path
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 5 || parts[4] == "" {
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"success": "false", "message": "Missing following ID in path"})
		return
	}
	followingID := parts[4] // Expected format: /api/v1/follows/{id}

	followMutex.Lock()
	defer followMutex.Unlock()

	// 1. Check if the follower exists and is following the target
	if _, ok := follows[followerID]; !ok || !follows[followerID][followingID] {
		// Not following, so the action is technically successful (idempotent delete)
		sendJSONResponse(w, http.StatusOK, map[string]string{"success": "true", "message": "Not currently following, but unfollow request acknowledged"})
		return
	}

	// 2. Perform unfollow
	delete(follows[followerID], followingID)

	log.Printf("User %s unfollowed %s", followerID, followingID)
	sendJSONResponse(w, http.StatusOK, map[string]string{"success": "true", "message": "Unfollow successful"})
}

// feedHandler provides the list of posts for the current user.
// Endpoint: /api/v1/feed
func feedHandler(w http.ResponseWriter, r *http.Request) {
	viewerID := getUserID(r)
	if viewerID == "" {
		sendJSONResponse(w, http.StatusUnauthorized, map[string]string{"success": "false", "message": "X-User-ID header missing"})
		return
	}

	postCommentMutex.RLock()
	defer postCommentMutex.RUnlock()

	var feedPosts []Post
	for _, p := range posts {
		// Mock IsLikedByMe status for demonstration
		p.IsLikedByMe = (p.ID == "p1" && viewerID == "user2") // Example only
		feedPosts = append(feedPosts, p)                      // Send all posts for easy testing
	}

	// Sort posts by creation time (newest first)
	for i := range feedPosts {
		for j := i + 1; j < len(feedPosts); j++ {
			if feedPosts[i].CreatedAt.Before(feedPosts[j].CreatedAt) {
				feedPosts[i], feedPosts[j] = feedPosts[j], feedPosts[i]
			}
		}
	}

	response := FeedResponse{
		Success: true,
		Data: struct {
			Posts []Post `json:"posts"`
		}{Posts: feedPosts},
	}
	sendJSONResponse(w, http.StatusOK, response)
}

// createPostHandler mocks post creation.
// Endpoint: /api/v1/posts
func createPostHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		sendJSONResponse(w, http.StatusMethodNotAllowed, nil)
		return
	}
	userID := getUserID(r)
	if userID == "" {
		sendJSONResponse(w, http.StatusUnauthorized, map[string]string{"success": "false", "message": "X-User-ID header missing"})
		return
	}

	var data map[string]string
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"success": "false", "message": "Invalid body"})
		return
	}

	postCommentMutex.Lock()
	defer postCommentMutex.Unlock()

	newPost := Post{
		ID:           fmt.Sprintf("p%d", len(posts)+1),
		UserID:       userID,
		Content:      data["content"],
		CreatedAt:    time.Now(),
		LikeCount:    0,
		CommentCount: 0,
	}

	posts = append(posts, newPost)
	log.Printf("New post created by %s", userID)
	sendJSONResponse(w, http.StatusCreated, map[string]string{"success": "true", "message": "Post created"})
}

// --- COMMENT HANDLERS (พร้อม Debug และ Dual-Key Fallback) ---

// postCommentsRouter handles both GET (fetch comments) and POST (create comment) requests
// Endpoint: /api/v1/posts/{post_id}/comments
func postCommentsRouter(w http.ResponseWriter, r *http.Request) {
	// 1. Correctly extract postID from /api/v1/posts/p1/comments
	parts := strings.Split(r.URL.Path, "/")

	if len(parts) < 5 || parts[4] == "" {
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"success": "false", "message": "Missing Post ID in path"})
		return
	}
	postID := parts[4] // Extracts "p1"

	switch r.Method {
	case "GET":
		handleGetComments(w, r, postID)
	case "POST":
		handleCreateComment(w, r, postID)
	default:
		sendJSONResponse(w, http.StatusMethodNotAllowed, nil)
	}
}

// handleGetComments implements the GET /api/v1/posts/{post_id}/comments logic
func handleGetComments(w http.ResponseWriter, r *http.Request, postID string) {
	postCommentMutex.RLock()
	defer postCommentMutex.RUnlock()

	var postComments []Comment
	for _, c := range comments {
		if c.PostID == postID {
			postComments = append(postComments, c)
		}
	}

	// Sort comments by creation time (newest first)
	for i := range postComments {
		for j := i + 1; j < len(postComments); j++ {
			if postComments[i].CreatedAt.Before(postComments[j].CreatedAt) {
				postComments[i], postComments[j] = postComments[j], postComments[i]
			}
		}
	}

	// Response structure for comments
	sendJSONResponse(w, http.StatusOK, map[string]interface{}{"success": true, "data": postComments})
}

// handleCreateComment implements the POST /api/v1/posts/{post_id}/comments logic
func handleCreateComment(w http.ResponseWriter, r *http.Request, postID string) {
	userID := getUserID(r)
	if userID == "" {
		sendJSONResponse(w, http.StatusUnauthorized, map[string]string{"success": "false", "message": "X-User-ID header missing"})
		return
	}

	// --- ขั้นตอนที่ 1: อ่าน Raw Body สำหรับ Debug ---
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("ERROR: Failed to read request body for post %s. Error: %v", postID, err)
		sendJSONResponse(w, http.StatusInternalServerError, map[string]string{"success": "false", "message": "Failed to read request data."})
		return
	}
	// โชว์ Raw Payload ที่เข้ามา
	log.Printf("DEBUG (STEP 1): Raw incoming comment payload for post %s: %s", postID, string(body))

	var req CreateCommentRequest
	if err := json.Unmarshal(body, &req); err != nil {
		// หาก Unmarshal ล้มเหลว (เช่น ไม่ใช่ JSON เลย)
		log.Printf("FATAL ERROR (STEP 2): JSON Unmarshal failed on post %s. Error: %v", postID, err)
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"success": "false", "message": "Invalid JSON format. Check console for raw payload debug."})
		return
	}

	// --- ขั้นตอนที่ 3: ตรวจสอบ Content โดยใช้ Fallback Key ---
	commentContent := req.Content
	// ถ้า Content ว่าง แต่ Text มีค่า ให้ใช้ Text แทน (เพื่อแก้ปัญหา key mismatch)
	if commentContent == "" && req.Text != "" {
		commentContent = req.Text
	}

	if commentContent == "" {
		// หากเข้าเงื่อนไขนี้ ให้ตรวจสอบใน Go Console ว่า Raw Payload ที่แสดงออกมามีคีย์ "content" หรือ "text" จริงหรือไม่
		log.Printf("CRITICAL WARNING (STEP 3): Comment content is empty for post %s. Payload: %s", postID, string(body))
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"success": "false", "message": "Comment content cannot be empty. Check Backend console for CRITICAL WARNING log."})
		return
	}

	postCommentMutex.Lock()
	defer postCommentMutex.Unlock()

	// 1. Create the new comment
	newComment := Comment{
		ID:        fmt.Sprintf("c%d", len(comments)+1),
		PostID:    postID,
		UserID:    userID,
		Content:   commentContent, // ใช้อันที่ถูกเลือกแล้ว
		CreatedAt: time.Now(),
	}
	comments = append(comments, newComment)

	// 2. Increment CommentCount on the corresponding post
	postFound := false
	for i, p := range posts {
		if p.ID == postID {
			posts[i].CommentCount++
			postFound = true
			break
		}
	}

	if !postFound {
		log.Printf("Warning: Comment created for non-existent post ID: %s", postID)
	}

	// บันทึกความสำเร็จที่ชัดเจน
	log.Printf("SUCCESS (STEP 4): New comment created by %s on post %s. Content: %s", userID, postID, newComment.Content)
	sendJSONResponse(w, http.StatusCreated, map[string]string{"success": "true", "message": "Comment created", "id": newComment.ID})
}

// --- 4. MAIN SETUP ---

func main() {
	mux := http.NewServeMux()

	// Map API paths to handlers
	mux.HandleFunc("/api/v1/feed", feedHandler)
	mux.HandleFunc("/api/v1/posts", createPostHandler)

	// Handles /api/v1/posts/{post_id}/comments (GET/POST)
	// การใช้ /api/v1/posts/ ต้องมาก่อน /api/v1/posts
	mux.HandleFunc("/api/v1/posts/", postCommentsRouter)

	// Follows handlers
	mux.HandleFunc("/api/v1/follows", followsHandler)
	mux.HandleFunc("/api/v1/follows/", followsHandler)

	// Apply CORS middleware to the entire router
	handler := corsMiddleware(mux)

	port := ":3000"
	fmt.Printf("Backend server listening on %s\n", port)
	log.Fatal(http.ListenAndServe(port, handler))
}
