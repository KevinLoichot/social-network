package domain

import "time"

// Follow represents a follow relationship between two users.
type Follow struct {
	ID          int64     `json:"id"`
	FollowerID  int64     `json:"followerId"`
	FollowingID int64     `json:"followingId"`
	Status      string    `json:"status"` // "pending" or "accepted"
	CreatedAt   time.Time `json:"createdAt"`
}
