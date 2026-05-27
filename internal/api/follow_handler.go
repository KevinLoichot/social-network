package api

import "social-network/internal/domain"

// FollowHandler handles follow-related routes.
type FollowHandler struct {
	followService domain.FollowService
}

// NewFollowHandler creates a FollowHandler with the given follow service.
func NewFollowHandler(fs domain.FollowService) *FollowHandler {
	return &FollowHandler{followService: fs}
}
