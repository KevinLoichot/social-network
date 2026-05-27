package domain

import "time"

// User represents a registered user.
type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"userName"`
	Email        string    `json:"email"`
	Password     string    `json:"password"`
	FirstName    string    `json:"firstName"`
	LastName     string    `json:"lastName"`
	DateOfBirth  string    `json:"dateOfBirth"`
	Avatar       string    `json:"avatar"`
	Nickname     string    `json:"nickname"`
	AboutMe      string    `json:"aboutMe"`
	IsPublic     bool      `json:"isPublic"`
	CreatedAt    time.Time `json:"createdAt"`
}

// UserRepository defines the data access interface for users.
type UserRepository interface {
	Create(user *User) error
	GetByID(id int64) (*User, error)
	GetByUsername(username string) (*User, error)
	GetByEmail(email string) (*User, error)
	GetAll() ([]User, error)
	UpdatePrivacy(userID int64, isPublic bool) error
}

// UserService defines the business logic interface for user management.
type UserService interface {
	Register(username, email, password, firstName, lastName, dateOfBirth, avatar, nickname, aboutMe string) error
	GetByID(id int64) (*User, error)
	UpdatePrivacy(userID int64, isPublic bool) error
	List() ([]User, error)
}
