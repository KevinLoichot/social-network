package repositories

import (
	"database/sql"
	"social-network/internal/domain"
)

type commentRepository struct {
	db *sql.DB
}

// NewCommentRepository creates a commentRepository backed by the given database.
func NewCommentRepository(db *sql.DB) domain.CommentRepository {
	return &commentRepository{db: db}
}

// GetByPostID returns all comments for the given post, ordered by creation date ascending.
func (r *commentRepository) GetByPostID(postID int64) ([]domain.Comment, error) {
	rows, err := r.db.Query(`
		SELECT
			c.id, c.post_id, c.content, u.username,
			COALESCE(c.image_path, ''),
			c.created_at, c.updated_at
		FROM comments c
		JOIN users u ON c.user_id = u.id
		WHERE c.post_id = ?
		ORDER BY c.created_at ASC
	`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []domain.Comment
	for rows.Next() {
		var c domain.Comment
		if err := rows.Scan(&c.ID, &c.PostID, &c.Content, &c.UserName,
			&c.ImagePath, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	return comments, nil
}

// Insert creates a new comment with an optional image on the given post.
func (r *commentRepository) Insert(postID int64, content, imagePath string, userID int64) error {
	_, err := r.db.Exec(`
		INSERT INTO comments (content, image_path, post_id, user_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, datetime('now'), datetime('now'))
	`, content, nullableString(imagePath), postID, userID)
	return err
}
