// internal/repository/postgres/postgres_repository.go
package postgres

import (
	"database/sql"
	"fmt"
	"mini-facebook-feed/internal/domain"

	"github.com/lib/pq"
)

type PostgresStorage struct {
	db *sql.DB
}

func NewPostgresStorage(connectionString string) (*PostgresStorage, error) {
	db, err := sql.Open("postgres", connectionString)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &PostgresStorage{db: db}, nil
}

// --- User Repository Implementation ---

func (p *PostgresStorage) CreateUser(user *domain.User) error {
	query := `
        INSERT INTO users (id, username, created_at)
        VALUES ($1, $2, $3)
    `
	_, err := p.db.Exec(query, user.ID, user.Username, user.CreatedAt)
	return err
}

func (p *PostgresStorage) GetUserByID(id string) (*domain.User, error) {
	query := `
        SELECT id, username, created_at
        FROM users
        WHERE id = $1
    `

	var user domain.User
	err := p.db.QueryRow(query, id).Scan(
		&user.ID,
		&user.Username,
		&user.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (p *PostgresStorage) UserExists(id string) bool {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)`
	var exists bool
	err := p.db.QueryRow(query, id).Scan(&exists)
	return err == nil && exists
}

// --- Post Repository Implementation ---

func (p *PostgresStorage) CreatePost(post *domain.Post) error {
	query := `
        INSERT INTO posts (id, user_id, content, created_at, like_count, comment_count)
        VALUES ($1, $2, $3, $4, $5, $6)
    `
	_, err := p.db.Exec(query,
		post.ID,
		post.UserID,
		post.Content,
		post.CreatedAt,
		post.LikeCount,
		post.CommentCount,
	)
	return err
}

func (p *PostgresStorage) GetPostByID(id string) (*domain.Post, error) {
	query := `
        SELECT id, user_id, content, created_at, like_count, comment_count
        FROM posts
        WHERE id = $1
    `

	var post domain.Post
	err := p.db.QueryRow(query, id).Scan(
		&post.ID,
		&post.UserID,
		&post.Content,
		&post.CreatedAt,
		&post.LikeCount,
		&post.CommentCount,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("post not found")
	}
	if err != nil {
		return nil, err
	}

	return &post, nil
}

// Critical query for feed performance
func (p *PostgresStorage) GetPostsByUserIDs(userIDs []string, limit, offset int) ([]*domain.Post, error) {
	// Using ANY() for efficient IN clause with prepared statements
	query := `
        SELECT id, user_id, content, created_at, like_count, comment_count
        FROM posts
        WHERE user_id = ANY($1)
        ORDER BY created_at DESC
        LIMIT $2 OFFSET $3
    `

	rows, err := p.db.Query(query, pq.Array(userIDs), limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*domain.Post
	for rows.Next() {
		var post domain.Post
		if err := rows.Scan(
			&post.ID,
			&post.UserID,
			&post.Content,
			&post.CreatedAt,
			&post.LikeCount,
			&post.CommentCount,
		); err != nil {
			return nil, err
		}
		posts = append(posts, &post)
	}

	return posts, rows.Err()
}

func (p *PostgresStorage) IncrementPostLikeCount(postID string) error {
	query := `
        UPDATE posts
        SET like_count = like_count + 1
        WHERE id = $1
    `
	_, err := p.db.Exec(query, postID)
	return err
}

func (p *PostgresStorage) DecrementPostLikeCount(postID string) error {
	query := `
        UPDATE posts
        SET like_count = GREATEST(like_count - 1, 0)
        WHERE id = $1
    `
	_, err := p.db.Exec(query, postID)
	return err
}

func (p *PostgresStorage) IncrementPostCommentCount(postID string) error {
	query := `
        UPDATE posts
        SET comment_count = comment_count + 1
        WHERE id = $1
    `
	_, err := p.db.Exec(query, postID)
	return err
}

// --- Like Repository Implementation ---

func (p *PostgresStorage) CreateLike(like *domain.Like) error {
	query := `
        INSERT INTO likes (id, post_id, user_id, created_at)
        VALUES ($1, $2, $3, $4)
    `
	_, err := p.db.Exec(query, like.ID, like.PostID, like.UserID, like.CreatedAt)
	return err
}

func (p *PostgresStorage) DeleteLike(userID, postID string) error {
	query := `
        DELETE FROM likes
        WHERE user_id = $1 AND post_id = $2
    `
	_, err := p.db.Exec(query, userID, postID)
	return err
}

func (p *PostgresStorage) LikeExists(userID, postID string) bool {
	query := `
        SELECT EXISTS(
            SELECT 1 FROM likes
            WHERE user_id = $1 AND post_id = $2
        )
    `
	var exists bool
	_ = p.db.QueryRow(query, userID, postID).Scan(&exists)
	return exists
}

// Batch query for feed optimization
func (p *PostgresStorage) GetLikesByPostIDs(postIDs []string, userID string) (map[string]bool, error) {
	query := `
        SELECT post_id
        FROM likes
        WHERE user_id = $1 AND post_id = ANY($2)
    `

	rows, err := p.db.Query(query, userID, pq.Array(postIDs))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]bool)
	for _, postID := range postIDs {
		result[postID] = false
	}

	for rows.Next() {
		var postID string
		if err := rows.Scan(&postID); err != nil {
			return nil, err
		}
		result[postID] = true
	}

	return result, rows.Err()
}

// --- Follow Repository Implementation ---

func (p *PostgresStorage) CreateFollow(follow *domain.Follow) error {
	query := `
        INSERT INTO follows (id, follower_id, following_id, created_at)
        VALUES ($1, $2, $3, $4)
    `
	_, err := p.db.Exec(query,
		follow.ID,
		follow.FollowerID,
		follow.FollowingID,
		follow.CreatedAt,
	)
	return err
}

func (p *PostgresStorage) DeleteFollow(followerID, followingID string) error {
	query := `
        DELETE FROM follows
        WHERE follower_id = $1 AND following_id = $2
    `
	_, err := p.db.Exec(query, followerID, followingID)
	return err
}

func (p *PostgresStorage) FollowExists(followerID, followingID string) bool {
	query := `
        SELECT EXISTS(
            SELECT 1 FROM follows
            WHERE follower_id = $1 AND following_id = $2
        )
    `
	var exists bool
	_ = p.db.QueryRow(query, followerID, followingID).Scan(&exists)
	return exists
}

func (p *PostgresStorage) GetFollowingIDs(followerID string) ([]string, error) {
	query := `
        SELECT following_id
        FROM follows
        WHERE follower_id = $1
    `

	rows, err := p.db.Query(query, followerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var followingIDs []string
	for rows.Next() {
		var followingID string
		if err := rows.Scan(&followingID); err != nil {
			return nil, err
		}
		followingIDs = append(followingIDs, followingID)
	}

	return followingIDs, rows.Err()
}

// --- Comment Repository Implementation ---

func (p *PostgresStorage) CreateComment(comment *domain.Comment) error {
	query := `
        INSERT INTO comments (id, post_id, user_id, content, created_at)
        VALUES ($1, $2, $3, $4, $5)
    `
	// ใช้ Transaction เพื่อความปลอดภัย (ถ้า insert comment ได้ ต้องบวก count ได้ด้วย)
	tx, err := p.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. Insert ตัว Comment
	if _, err := tx.Exec(query, comment.ID, comment.PostID, comment.UserID, comment.Content, comment.CreatedAt); err != nil {
		return err
	}

	// 2. Update จำนวน Comment ใน Post (+1)
	incrementQuery := `UPDATE posts SET comment_count = comment_count + 1 WHERE id = $1`
	if _, err := tx.Exec(incrementQuery, comment.PostID); err != nil {
		return err
	}

	return tx.Commit()
}

func (p *PostgresStorage) GetCommentsByPostID(postID string) ([]*domain.Comment, error) {
	query := `
        SELECT id, post_id, user_id, content, created_at 
        FROM comments 
        WHERE post_id = $1 
        ORDER BY created_at ASC
    `
	rows, err := p.db.Query(query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []*domain.Comment
	for rows.Next() {
		var c domain.Comment
		if err := rows.Scan(&c.ID, &c.PostID, &c.UserID, &c.Content, &c.CreatedAt); err != nil {
			return nil, err
		}
		comments = append(comments, &c)
	}
	return comments, rows.Err()
}
