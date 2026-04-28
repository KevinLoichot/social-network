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
			c.id,
			c.post_id,
			c.content,
			u.username,
			c.created_at,
			c.updated_at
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
		err := rows.Scan(
			&c.ID,
			&c.PostID,
			&c.Content,
			&c.UserName,
			&c.CreatedAt,
			&c.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		comments = append(comments, c)
	}

	return comments, nil
}

// Insert creates a new comment on the given post by the given user.
func (r *commentRepository) Insert(postID int64, content string, userID int64) error {
	_, err := r.db.Exec(`
		INSERT INTO comments (content, post_id, user_id, created_at, updated_at)
		VALUES (?, ?, ?, datetime('now'), datetime('now'))
	`, content, postID, userID)

	return err
}
