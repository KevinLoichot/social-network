package domain

import "time"

// Session represents an authenticated user session stored in the database.
type Session struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"userId"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
	CreatedAt time.Time `json:"createdAt"`
}

// IsExpired reports whether the session has passed its expiration time.
func (s *Session) IsExpired() bool {
	return time.Now().After(s.ExpiresAt)
}

// SessionRepository defines the data access interface for sessions.
type SessionRepository interface {
	Create(session *Session) error
	GetByToken(token string) (*Session, error)
	DeleteByToken(token string) error
	DeleteByUserID(userID int64) error
}

// AuthService defines the business logic interface for authentication.
type AuthService interface {
	Login(email, password string) (string, error)
	Logout(token string) error
	GetUserByToken(token string) (*User, error)
}
