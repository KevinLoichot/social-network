package domain

import "time"

// Event represents a group event.
type Event struct {
	ID          int64     `json:"id"`
	GroupID     int64     `json:"groupId"`
	CreatorID   int64     `json:"creatorId"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	EventDate   time.Time `json:"eventDate"`
	CreatedAt   time.Time `json:"createdAt"`
}

// EventResponse represents a user's RSVP to an event.
type EventResponse struct {
	EventID int64  `json:"eventId"`
	UserID  int64  `json:"userId"`
	Option  string `json:"option"` // "going" or "not_going"
}
