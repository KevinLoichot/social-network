package api

import (
	"encoding/json"
	"net/http"

	"social-network/internal/domain"
	"social-network/internal/middleware"
)

// FollowHandler handles follow-related routes.
type FollowHandler struct {
	followService domain.FollowService
}

// NewFollowHandler creates a FollowHandler with the given follow service.
func NewFollowHandler(fs domain.FollowService) *FollowHandler {
	return &FollowHandler{followService: fs}
}

// HandleFollow handles POST /api/follow — follow a user.
func (h *FollowHandler) HandleFollow(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	requester, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		FollowingID int64 `json:"followingId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if err := h.followService.Follow(requester.ID, req.FollowingID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	writeJSON(w, map[string]string{"message": "follow request sent"})
}
