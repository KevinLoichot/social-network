package repositories

import (
	"database/sql"
	"social-network/internal/domain"
)

type postRepository struct {
	db *sql.DB
}

// NewPostRepository creates a postRepository backed by the given database.
func NewPostRepository(db *sql.DB) domain.PostRepository {
	return &postRepository{db: db}
}

// GetAll returns posts visible to requesterID, applying privacy rules:
//   - public: visible to everyone
//   - almost_private: visible if requester follows the author (accepted)
//   - private: visible only if requester is in post_allowed_users
//   - always visible to the post owner
func (r *postRepository) GetAll(requesterID int64) ([]domain.Post, error) {
	rows, err := r.db.Query(`
		SELECT
			p.id, p.title, p.content, u.username,
			p.privacy, COALESCE(p.image_path, ''),
			p.created_at, p.updated_at
		FROM posts p
		JOIN users u ON p.user_id = u.id
		WHERE p.privacy = 'public'
		   OR p.user_id = ?
		   OR (p.privacy = 'almost_private' AND EXISTS (
				SELECT 1 FROM follows f
				WHERE f.follower_id = ? AND f.following_id = p.user_id AND f.status = 'accepted'
		   ))
		   OR (p.privacy = 'private' AND EXISTS (
				SELECT 1 FROM post_allowed_users pau
				WHERE pau.post_id = p.id AND pau.user_id = ?
		   ))
		ORDER BY p.created_at DESC
	`, requesterID, requesterID, requesterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanPosts(rows)
}

// GetByID returns a single post by its ID, or nil if not found.
func (r *postRepository) GetByID(id int64) (*domain.Post, error) {
	row := r.db.QueryRow(`
		SELECT
			p.id, p.title, p.content, u.username,
			p.privacy, COALESCE(p.image_path, ''),
			p.created_at, p.updated_at
		FROM posts p
		JOIN users u ON p.user_id = u.id
		WHERE p.id = ?
	`, id)

	p := &domain.Post{}
	err := row.Scan(&p.ID, &p.Title, &p.Content, &p.UserName,
		&p.Privacy, &p.ImagePath, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

// GetByUserID returns all posts created by the given user.
func (r *postRepository) GetByUserID(userID int64) ([]domain.Post, error) {
	rows, err := r.db.Query(`
		SELECT
			p.id, p.title, p.content, u.username,
			p.privacy, COALESCE(p.image_path, ''),
			p.created_at, p.updated_at
		FROM posts p
		JOIN users u ON p.user_id = u.id
		WHERE p.user_id = ?
		ORDER BY p.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanPosts(rows)
}

// GetLikedByUser returns all posts that the given user has liked.
func (r *postRepository) GetLikedByUser(userID int64) ([]domain.Post, error) {
	rows, err := r.db.Query(`
		SELECT DISTINCT
			p.id, p.title, p.content, u.username,
			p.privacy, COALESCE(p.image_path, ''),
			p.created_at, p.updated_at
		FROM posts p
		JOIN users u ON p.user_id = u.id
		JOIN reactions r ON r.target_id = p.id
		WHERE r.user_id = ?
		  AND r.target_type = 'posts'
		  AND r.value = 1
		ORDER BY p.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanPosts(rows)
}

// Insert creates a new post and returns the auto-generated post ID.
func (r *postRepository) Insert(title, content, privacy, imagePath string, userID int64) (int64, error) {
	res, err := r.db.Exec(`
		INSERT INTO posts (title, content, privacy, image_path, user_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, datetime('now'), datetime('now'))`,
		title, content, privacy, nullableString(imagePath), userID)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// AddAllowedUser grants a user access to a private post.
func (r *postRepository) AddAllowedUser(postID, userID int64) error {
	_, err := r.db.Exec(
		`INSERT OR IGNORE INTO post_allowed_users (post_id, user_id) VALUES (?, ?)`,
		postID, userID,
	)
	return err
}

// scanPosts reads multiple post rows from a Rows result.
func scanPosts(rows *sql.Rows) ([]domain.Post, error) {
	var posts []domain.Post
	for rows.Next() {
		var p domain.Post
		if err := rows.Scan(&p.ID, &p.Title, &p.Content, &p.UserName,
			&p.Privacy, &p.ImagePath, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}
	return posts, nil
}
