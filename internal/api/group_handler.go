package api

import (
	"encoding/json"
	"net/http"

	"social-network/internal/domain"
	"social-network/internal/middleware"
)

// GroupHandler handles group-related routes.
type GroupHandler struct {
	groupService domain.GroupService
}

// NewGroupHandler creates a GroupHandler with the given group service.
func NewGroupHandler(gs domain.GroupService) *GroupHandler {
	return &GroupHandler{groupService: gs}
}

// HandleCreateGroup handles POST /api/groups — create a new group.
func (h *GroupHandler) HandleCreateGroup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if err := h.groupService.CreateGroup(req.Title, req.Description, user.ID); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	writeJSON(w, map[string]string{"message": "group created"})
}
