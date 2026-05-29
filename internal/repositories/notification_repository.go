package repositories

import (
	"database/sql"
	"social-network/internal/domain"
)

type notificationRepository struct {
	db *sql.DB
}

// NewNotificationRepository creates a notificationRepository backed by the given database.
func NewNotificationRepository(db *sql.DB) domain.NotificationRepository {
	return &notificationRepository{db: db}
}

// Create inserts a new notification and sets n.ID to the auto-generated primary key.
func (r *notificationRepository) Create(n *domain.Notification) error {
	res, err := r.db.Exec(
		`INSERT INTO notifications (user_id, type, ref_id) VALUES (?, ?, ?)`,
		n.UserID, n.Type, n.RefID,
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	n.ID = id
	return nil
}

// GetUnread returns all unread notifications for a user, newest first.
func (r *notificationRepository) GetUnread(userID int64) ([]domain.Notification, error) {
	rows, err := r.db.Query(
		`SELECT id, user_id, type, COALESCE(ref_id,0), read, created_at
		 FROM notifications WHERE user_id = ? AND read = 0 ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notifs []domain.Notification
	for rows.Next() {
		var n domain.Notification
		var readInt int
		if err := rows.Scan(&n.ID, &n.UserID, &n.Type, &n.RefID, &readInt, &n.CreatedAt); err != nil {
			return nil, err
		}
		n.Read = readInt == 1
		notifs = append(notifs, n)
	}
	return notifs, nil
}

// MarkRead sets read=1 for the given notification.
func (r *notificationRepository) MarkRead(id int64) error {
	_, err := r.db.Exec(`UPDATE notifications SET read = 1 WHERE id = ?`, id)
	return err
}
