package services

import (
	"errors"
	"social-network/internal/domain"
	"time"
)

type eventService struct {
	repo          domain.EventRepository
	groupRepo     domain.GroupRepository
	notifService  domain.NotificationService
}

// NewEventService creates an eventService backed by the given repositories.
func NewEventService(repo domain.EventRepository, groupRepo domain.GroupRepository, notifService domain.NotificationService) domain.EventService {
	return &eventService{repo: repo, groupRepo: groupRepo, notifService: notifService}
}

// CreateEvent creates a new event in a group and notifies all accepted members.
func (s *eventService) CreateEvent(groupID, creatorID int64, title, description, eventDate string) error {
	if title == "" {
		return errors.New("title cannot be empty")
	}
	if eventDate == "" {
		return errors.New("event_date cannot be empty")
	}

	ok, err := s.groupRepo.IsMember(groupID, creatorID)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("only group members can create events")
	}

	date, err := time.Parse(time.RFC3339, eventDate)
	if err != nil {
		// Try simpler format
		date, err = time.Parse("2006-01-02T15:04", eventDate)
		if err != nil {
			return errors.New("invalid event_date format (use RFC3339 or 2006-01-02T15:04)")
		}
	}

	event := &domain.Event{
		GroupID:     groupID,
		CreatorID:   creatorID,
		Title:       title,
		Description: description,
		EventDate:   date,
	}
	if err := s.repo.Create(event); err != nil {
		return err
	}

	// Notify all accepted group members (except creator)
	members, err := s.groupRepo.GetMembers(groupID)
	if err != nil {
		return err
	}
	for _, m := range members {
		if m.UserID == creatorID || m.Status != "accepted" {
			continue
		}
		_ = s.notifService.Notify(m.UserID, "group_event", event.ID)
	}

	return nil
}

// GetGroupEvents returns all events for a group.
func (s *eventService) GetGroupEvents(groupID int64) ([]domain.Event, error) {
	return s.repo.GetByGroupID(groupID)
}

// Respond records a user's RSVP for an event.
func (s *eventService) Respond(eventID, userID int64, option string) error {
	if option != "going" && option != "not_going" {
		return errors.New("option must be 'going' or 'not_going'")
	}
	return s.repo.Respond(eventID, userID, option)
}
