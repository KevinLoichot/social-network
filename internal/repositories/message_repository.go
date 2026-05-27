package repositories

import (
	"database/sql"
	"social-network/internal/domain"
)

type messageRepository struct {
	db *sql.DB
}

// NewMessageRepository creates a messageRepository backed by the given database.
func NewMessageRepository(db *sql.DB) domain.MessageRepository {
	return &messageRepository{db: db}
}

// Save inserts a new message and sets msg.ID and msg.CreatedAt from the database.
func (r *messageRepository) Save(msg *domain.Message) error {
	res, err := r.db.Exec(`                                                                                                                                                                  
        INSERT INTO messages (content, sender_id, receiver_id)                                                                                                                           
        VALUES (?, ?, ?)`,
		msg.Content,
		msg.SenderID,
		msg.ReceiverID,
	)
	if err != nil {
		return err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	msg.ID = id

	err = r.db.QueryRow(`
		SELECT m.created_at, u.username
		FROM messages m
		JOIN users u ON u.id = m.sender_id
		WHERE m.id = ?`, id).Scan(&msg.CreatedAt, &msg.SenderUsername)
	if err != nil {
		return err
	}

	return nil
}

/*
GetConversation returns messages exchanged between two users, ordered by most recent first.
Results are paginated using limit and offset.
*/
func (r *messageRepository) GetConversation(userA, userB int64, limit, offset int) ([]domain.Message, error) {
	rows, err := r.db.Query(`
		SELECT m.id, m.sender_id, u.username, m.receiver_id, m.content, m.created_at
		FROM messages m
		JOIN users u ON u.id = m.sender_id
		WHERE (m.sender_id = ? AND m.receiver_id = ?)
		   OR (m.sender_id = ? AND m.receiver_id = ?)
		ORDER BY m.created_at DESC
		LIMIT ? OFFSET ?`,
		userA, userB, userB, userA, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []domain.Message

	for rows.Next() {
		var m domain.Message
		err := rows.Scan(&m.ID, &m.SenderID, &m.SenderUsername, &m.ReceiverID, &m.Content, &m.CreatedAt)
		if err != nil {
			return nil, err
		}
		messages = append(messages, m)
	}

	return messages, nil
}

/*
GetConversationSummaries returns one summary per conversation for the given user:
the other user's ID, the last message timestamp, and the count of unread messages.
*/
func (r *messageRepository) GetConversationSummaries(userID int64) ([]domain.ConversationSummary, error) {
	rows, err := r.db.Query(`
		SELECT
			CASE WHEN sender_id = ? THEN receiver_id ELSE sender_id END AS other_user_id,
			MAX(created_at) AS last_message_at,
			SUM(CASE WHEN receiver_id = ? AND read = 0 THEN 1 ELSE 0 END) AS unread_count
		FROM messages
		WHERE sender_id = ? OR receiver_id = ?
		GROUP BY other_user_id`,
		userID, userID, userID, userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var summaries []domain.ConversationSummary

	for rows.Next() {
		var s domain.ConversationSummary
		if err := rows.Scan(&s.OtherUserID, &s.LastMessageAt, &s.UnreadCount); err != nil {
			return nil, err
		}
		summaries = append(summaries, s)
	}

	return summaries, nil
}

// MarkAsRead marks all unread messages from senderID to receiverID as read.
func (r *messageRepository) MarkAsRead(receiverID, senderID int64) error {
	_, err := r.db.Exec(`
		UPDATE messages SET read = 1
		WHERE receiver_id = ? AND sender_id = ? AND read = 0`,
		receiverID, senderID,
	)
	return err
}
