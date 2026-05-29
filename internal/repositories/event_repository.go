package repositories

import (
	"database/sql"
	"social-network/internal/domain"
	"time"
)

type eventRepository struct {
	db *sql.DB
}

// NewEventRepository creates an eventRepository backed by the given database.
func NewEventRepository(db *sql.DB) domain.EventRepository {
	return &eventRepository{db: db}
}

// Create inserts a new event and sets event.ID to the auto-generated primary key.
func (r *eventRepository) Create(event *domain.Event) error {
	res, err := r.db.Exec(
		`INSERT INTO events (group_id, creator_id, title, description, event_date) VALUES (?, ?, ?, ?, ?)`,
		event.GroupID, event.CreatorID, event.Title,
		nullableString(event.Description), event.EventDate.Format(time.RFC3339),
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	event.ID = id
	return nil
}

// GetByGroupID returns all events for a group, ordered by event_date ascending.
func (r *eventRepository) GetByGroupID(groupID int64) ([]domain.Event, error) {
	rows, err := r.db.Query(
		`SELECT id, group_id, creator_id, title, COALESCE(description,''), event_date, created_at
		 FROM events WHERE group_id = ? ORDER BY event_date ASC`, groupID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []domain.Event
	for rows.Next() {
		var e domain.Event
		if err := rows.Scan(&e.ID, &e.GroupID, &e.CreatorID, &e.Title,
			&e.Description, &e.EventDate, &e.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, nil
}

// GetByID returns a single event by its primary key. Returns nil, nil if not found.
func (r *eventRepository) GetByID(id int64) (*domain.Event, error) {
	row := r.db.QueryRow(
		`SELECT id, group_id, creator_id, title, COALESCE(description,''), event_date, created_at
		 FROM events WHERE id = ?`, id,
	)
	e := &domain.Event{}
	err := row.Scan(&e.ID, &e.GroupID, &e.CreatorID, &e.Title,
		&e.Description, &e.EventDate, &e.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return e, nil
}

// Respond inserts or replaces a user's RSVP for an event.
func (r *eventRepository) Respond(eventID, userID int64, option string) error {
	_, err := r.db.Exec(
		`INSERT INTO event_responses (event_id, user_id, option) VALUES (?, ?, ?)
		 ON CONFLICT(event_id, user_id) DO UPDATE SET option = excluded.option`,
		eventID, userID, option,
	)
	return err
}
