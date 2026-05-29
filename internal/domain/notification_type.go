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

// NotificationRepository defines the data access interface for notifications.
type NotificationRepository interface {
	Create(n *Notification) error
	GetUnread(userID int64) ([]Notification, error)
	MarkRead(id int64) error
}

// NotificationService defines the business logic interface for notifications.
type NotificationService interface {
	Notify(userID int64, notifType string, refID int64) error
	GetUnread(userID int64) ([]Notification, error)
	MarkRead(id int64) error
}
