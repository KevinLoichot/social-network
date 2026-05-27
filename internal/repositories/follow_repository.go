package repositories

import "database/sql"

type followRepository struct {
	db *sql.DB
}

// NewFollowRepository creates a followRepository backed by the given database.
func NewFollowRepository(db *sql.DB) *followRepository {
	return &followRepository{db: db}
}
