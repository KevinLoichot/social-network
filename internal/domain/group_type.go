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

// GroupRepository defines the data access interface for groups.
type GroupRepository interface {
	Create(group *Group) error
	GetByID(id int64) (*Group, error)
	GetAll() ([]Group, error)
	GetMembers(groupID int64) ([]GroupMember, error)
	AddMember(groupID, userID, invitedBy int64, status string) error
	UpdateMemberStatus(groupID, userID int64, status string) error
	RemoveMember(groupID, userID int64) error
	IsMember(groupID, userID int64) (bool, error)
}
