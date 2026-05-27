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

// FollowService defines the business logic interface for follow management.
type FollowService interface {
	Follow(followerID, followingID int64) error
	Unfollow(followerID, followID int64) error
	AcceptFollow(followID, targetUserID int64) error
	DeclineFollow(followID, targetUserID int64) error
	GetFollowers(userID int64) ([]Follow, error)
	GetFollowing(userID int64) ([]Follow, error)
	IsFollowing(followerID, followingID int64) (bool, error)
}

// FollowRepository defines the data access interface for follows.
type FollowRepository interface {
	Create(follow *Follow) error
	GetByIDs(followerID, followingID int64) (*Follow, error)
	GetByID(id int64) (*Follow, error)
	UpdateStatus(id int64, status string) error
	Delete(id int64) error
	GetFollowers(userID int64) ([]Follow, error)
	GetFollowing(userID int64) ([]Follow, error)
	IsFollowing(followerID, followingID int64) (bool, error)
}
