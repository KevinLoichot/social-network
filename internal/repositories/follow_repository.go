package repositories

import (
	"database/sql"
	"social-network/internal/domain"
)

type followRepository struct {
	db *sql.DB
}

// NewFollowRepository creates a followRepository backed by the given database.
func NewFollowRepository(db *sql.DB) *followRepository {
	return &followRepository{db: db}
}

// Create inserts a new follow row and sets follow.ID to the auto-generated primary key.
func (r *followRepository) Create(follow *domain.Follow) error {
	res, err := r.db.Exec(
		`INSERT INTO follows (follower_id, following_id, status) VALUES (?, ?, ?)`,
		follow.FollowerID, follow.FollowingID, follow.Status,
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	follow.ID = id
	return nil
}
