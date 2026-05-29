package domain

import "time"

// Notification represents an in-app notification for a user.
type Notification struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"userId"`
	Type      string    `json:"type"` // follow_request, group_invitation, group_join_request, group_event
	RefID     int64     `json:"refId"`
	Read      bool      `json:"read"`
	CreatedAt time.Time `json:"createdAt"`
}
