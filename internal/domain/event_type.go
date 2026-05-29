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

// EventRepository defines the data access interface for events.
type EventRepository interface {
	Create(event *Event) error
	GetByGroupID(groupID int64) ([]Event, error)
	GetByID(id int64) (*Event, error)
	Respond(eventID, userID int64, option string) error
}

// EventService defines the business logic interface for events.
type EventService interface {
	CreateEvent(groupID, creatorID int64, title, description, eventDate string) error
	GetGroupEvents(groupID int64) ([]Event, error)
	Respond(eventID, userID int64, option string) error
}
