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
