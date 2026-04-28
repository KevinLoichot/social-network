package services

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"social-network/internal/domain"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type authService struct {
	userRepo    domain.UserRepository
	sessionRepo domain.SessionRepository
	sessionTTL  time.Duration
}

// NewAuthService creates an authService wired to the given user and session repositories.
func NewAuthService(
	userRepo domain.UserRepository,
	sessionRepo domain.SessionRepository) domain.AuthService {
	return &authService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		sessionTTL:  24 * time.Hour, // configurable session lifetime
	}
}

// generateSecureToken produces a cryptographically random 64-character hex token.
func generateSecureToken() (string, error) {
	bytes := make([]byte, 32)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

/*
Login authenticates a user by email or username and password.
On success, it creates a session and returns the session token.
*/
func (s *authService) Login(identifier, password string) (string, error) {
	user, err := s.userRepo.GetByEmail(identifier)
	if err != nil || user == nil {
		user, err = s.userRepo.GetByUsername(identifier)
		if err != nil || user == nil {
			return "", errors.New("❌ invalid credentials")
		}
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", errors.New("❌ invalid credentials")
	}

	token, err := generateSecureToken()
	if err != nil {
		return "", err
	}

	session := &domain.Session{
		UserID:    user.ID,
		Token:     token,
		ExpiresAt: time.Now().Add(s.sessionTTL),
	}

	err = s.sessionRepo.Create(session)
	if err != nil {
		return "", err
	}

	return token, nil
}

// Logout deletes the session identified by the given token.
func (s *authService) Logout(token string) error {
	return s.sessionRepo.DeleteByToken(token)
}

/*
GetUserByToken validates the session token and returns the associated user.
Returns nil if the session is not found or has expired.
*/
func (s *authService) GetUserByToken(token string) (*domain.User, error) {

	session, err := s.sessionRepo.GetByToken(token)
	if err != nil {
		return nil, err
	}
	if session == nil {
		return nil, nil
	}

	if session.IsExpired() {
		_ = s.sessionRepo.DeleteByToken(token)
		return nil, nil
	}

	return s.userRepo.GetByID(session.UserID)
}
