package repositories

import (
	"database/sql"
	"social-network/internal/domain"
)

type groupMessageRepository struct {
	db *sql.DB
}

// NewGroupMessageRepository creates a groupMessageRepository backed by the given database.
func NewGroupMessageRepository(db *sql.DB) domain.GroupMessageRepository {
	return &groupMessageRepository{db: db}
}

// Save persists a group message and fills in the generated ID, CreatedAt, and SenderUsername.
func (r *groupMessageRepository) Save(msg *domain.GroupMessage) error {
	query := `
		INSERT INTO group_messages (group_id, sender_id, content)
		VALUES (?, ?, ?)
	`
	result, err := r.db.Exec(query, msg.GroupID, msg.SenderID, msg.Content)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	msg.ID = id

	return r.db.QueryRow(
		`SELECT u.username, gm.created_at
		   FROM group_messages gm
		   JOIN users u ON u.id = gm.sender_id
		  WHERE gm.id = ?`, id,
	).Scan(&msg.SenderUsername, &msg.CreatedAt)
}

// GetByGroupID returns up to limit group messages for groupID, newest first, with pagination.
func (r *groupMessageRepository) GetByGroupID(groupID int64, limit, offset int) ([]domain.GroupMessage, error) {
	rows, err := r.db.Query(`
		SELECT gm.id, gm.group_id, gm.sender_id, u.username, gm.content, gm.created_at
		  FROM group_messages gm
		  JOIN users u ON u.id = gm.sender_id
		 WHERE gm.group_id = ?
		 ORDER BY gm.created_at DESC
		 LIMIT ? OFFSET ?
	`, groupID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var msgs []domain.GroupMessage
	for rows.Next() {
		var m domain.GroupMessage
		if err := rows.Scan(&m.ID, &m.GroupID, &m.SenderID, &m.SenderUsername, &m.Content, &m.CreatedAt); err != nil {
			return nil, err
		}
		msgs = append(msgs, m)
	}
	return msgs, rows.Err()
}
