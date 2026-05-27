package api

import (
	"social-network/internal/domain"
)

// UserHandler handles profile-related routes.
type UserHandler struct {
	userService domain.UserService
}

// NewUserHandler creates a UserHandler with the given user service.
func NewUserHandler(us domain.UserService) *UserHandler {
	return &UserHandler{userService: us}
}

// profileResponse is the full profile payload (no password).
type profileResponse struct {
	ID          int64  `json:"id"`
	Username    string `json:"userName"`
	FirstName   string `json:"firstName"`
	LastName    string `json:"lastName"`
	DateOfBirth string `json:"dateOfBirth"`
	Avatar      string `json:"avatar"`
	Nickname    string `json:"nickname"`
	AboutMe     string `json:"aboutMe"`
	IsPublic    bool   `json:"isPublic"`
}

// basicProfileResponse is returned for private profiles the requester cannot access.
type basicProfileResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"userName"`
	Avatar   string `json:"avatar"`
	IsPublic bool   `json:"isPublic"`
}
