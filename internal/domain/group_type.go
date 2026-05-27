package domain

import "time"

// Group represents a user-created group.
type Group struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	CreatorID   int64     `json:"creatorId"`
	CreatedAt   time.Time `json:"createdAt"`
}

// GroupMember represents a user's membership in a group.
type GroupMember struct {
	GroupID   int64     `json:"groupId"`
	UserID    int64     `json:"userId"`
	Status    string    `json:"status"` // "invited", "requested", "accepted"
	InvitedBy int64     `json:"invitedBy"`
	CreatedAt time.Time `json:"createdAt"`
}
