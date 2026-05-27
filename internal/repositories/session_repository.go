package repositories

import (
	"database/sql"
	"social-network/internal/domain"
)

type sessionRepository struct {
	db *sql.DB
}

// NewSessionRepository creates a sessionRepository backed by the given database.
func NewSessionRepository(db *sql.DB) domain.SessionRepository {
	return &sessionRepository{db: db}
}

// Create inserts a new session and sets session.ID to the auto-generated primary key.
func (r *sessionRepository) Create(session *domain.Session) error {
	res, err := r.db.Exec(`
		INSERT INTO sessions (user_id, token, expires_at)
		VALUES (?, ?, ?)`,
		session.UserID,
		session.Token,
		session.ExpiresAt,
	)
	if err != nil {
		return err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	session.ID = id

	return nil
}

// GetByToken retrieves a session by its token. Returns nil, nil if not found.
func (r *sessionRepository) GetByToken(token string) (*domain.Session, error) {
	row := r.db.QueryRow(`
		SELECT id, user_id, token, expires_at, created_at
		FROM sessions
		WHERE token = ?`,
		token,
	)

	session := &domain.Session{}
	err := row.Scan(
		&session.ID,
		&session.UserID,
		&session.Token,
		&session.ExpiresAt,
		&session.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return session, nil
}

// DeleteByToken removes a session identified by its token.
func (r *sessionRepository) DeleteByToken(token string) error {
	_, err := r.db.Exec(`
		DELETE FROM sessions
		WHERE token = ?`,
		token,
	)
	return err
}

// DeleteByUserID removes all sessions belonging to a user.
func (r *sessionRepository) DeleteByUserID(userID int64) error {
	_, err := r.db.Exec(`
		DELETE FROM sessions
		WHERE user_id = ?`,
		userID,
	)
	return err
}
