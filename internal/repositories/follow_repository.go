package repositories

import (
	"database/sql"
	"social-network/internal/domain"
)

type followRepository struct {
	db *sql.DB
}

// NewFollowRepository creates a followRepository backed by the given database.
func NewFollowRepository(db *sql.DB) domain.FollowRepository {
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

// scanFollow reads a full follow row from a QueryRow result.
func scanFollow(row *sql.Row) (*domain.Follow, error) {
	f := &domain.Follow{}
	err := row.Scan(&f.ID, &f.FollowerID, &f.FollowingID, &f.Status, &f.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return f, nil
}

// GetByIDs retrieves a follow by follower and following IDs. Returns nil, nil if not found.
func (r *followRepository) GetByIDs(followerID, followingID int64) (*domain.Follow, error) {
	row := r.db.QueryRow(
		`SELECT id, follower_id, following_id, status, created_at FROM follows WHERE follower_id = ? AND following_id = ?`,
		followerID, followingID,
	)
	return scanFollow(row)
}

// GetByID retrieves a follow by its primary key. Returns nil, nil if not found.
func (r *followRepository) GetByID(id int64) (*domain.Follow, error) {
	row := r.db.QueryRow(
		`SELECT id, follower_id, following_id, status, created_at FROM follows WHERE id = ?`, id,
	)
	return scanFollow(row)
}

// UpdateStatus changes the status of a follow row (e.g. pending → accepted).
func (r *followRepository) UpdateStatus(id int64, status string) error {
	_, err := r.db.Exec(`UPDATE follows SET status = ? WHERE id = ?`, status, id)
	return err
}

// Delete removes a follow row by its primary key.
func (r *followRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM follows WHERE id = ?`, id)
	return err
}

// scanFollows reads multiple follow rows from a Rows result.
func scanFollows(rows *sql.Rows) ([]domain.Follow, error) {
	var follows []domain.Follow
	for rows.Next() {
		var f domain.Follow
		if err := rows.Scan(&f.ID, &f.FollowerID, &f.FollowingID, &f.Status, &f.CreatedAt); err != nil {
			return nil, err
		}
		follows = append(follows, f)
	}
	return follows, nil
}

// GetFollowers returns all accepted follows where following_id = userID.
func (r *followRepository) GetFollowers(userID int64) ([]domain.Follow, error) {
	rows, err := r.db.Query(
		`SELECT id, follower_id, following_id, status, created_at FROM follows WHERE following_id = ? AND status = 'accepted'`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanFollows(rows)
}

// GetFollowing returns all accepted follows where follower_id = userID.
func (r *followRepository) GetFollowing(userID int64) ([]domain.Follow, error) {
	rows, err := r.db.Query(
		`SELECT id, follower_id, following_id, status, created_at FROM follows WHERE follower_id = ? AND status = 'accepted'`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanFollows(rows)
}

// IsFollowing returns true if an accepted follow exists from followerID to followingID.
func (r *followRepository) IsFollowing(followerID, followingID int64) (bool, error) {
	var count int
	err := r.db.QueryRow(
		`SELECT COUNT(*) FROM follows WHERE follower_id = ? AND following_id = ? AND status = 'accepted'`,
		followerID, followingID,
	).Scan(&count)
	return count > 0, err
}
