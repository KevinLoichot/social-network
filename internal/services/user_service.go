package services

import (
	"errors"
	"social-network/internal/domain"

	"golang.org/x/crypto/bcrypt"
)

type userService struct {
	repo domain.UserRepository
}

// NewUserService creates a userService backed by the given user repository.
func NewUserService(repo domain.UserRepository) domain.UserService {
	return &userService{repo: repo}
}

// Register validates uniqueness of email and username, hashes the password, and creates a new user.
func (s *userService) Register(username, email, password, firstName, lastName, dateOfBirth, avatar, nickname, aboutMe string) error {
	existingEmail, err := s.repo.GetByEmail(email)
	if err == nil && existingEmail != nil {
		return errors.New("❌ email already registered")
	}
	existingUsername, err := s.repo.GetByUsername(username)
	if err == nil && existingUsername != nil {
		return errors.New("❌ username already registered")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := domain.User{
		Username:    username,
		Email:       email,
		Password:    string(hashedPassword),
		FirstName:   firstName,
		LastName:    lastName,
		DateOfBirth: dateOfBirth,
		Avatar:      avatar,
		Nickname:    nickname,
		AboutMe:     aboutMe,
		IsPublic:    true,
	}

	return s.repo.Create(&user)
}

// GetByID returns a user by their ID.
func (s *userService) GetByID(id int64) (*domain.User, error) {
	return s.repo.GetByID(id)
}

// UpdatePrivacy sets the is_public flag for the given user.
func (s *userService) UpdatePrivacy(userID int64, isPublic bool) error {
	return s.repo.UpdatePrivacy(userID, isPublic)
}

// List sends the users list
func (s *userService) List() ([]domain.User, error) {
	return s.repo.GetAll()
}
