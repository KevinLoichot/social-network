package api

import (
	"encoding/json"
	"social-network/internal/domain"
	"social-network/internal/middleware"
	"net/http"
)

type ReactionHandler struct {
	reactionService domain.ReactionService
}

// NewReactionHandler creates a ReactionHandler with the given reaction service.
func NewReactionHandler(rs domain.ReactionService) *ReactionHandler {
	return &ReactionHandler{
		reactionService: rs,
	}
}

// HandleReaction handles POST /api/reactions — creates or updates a like/dislike on a post or comment.
func (h *ReactionHandler) HandleReaction(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok || user == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		TargetType domain.TargetType `json:"target_type"`
		TargetID   int64             `json:"target_id"`
		Value      int               `json:"value"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	if req.Value != 1 && req.Value != -1 {
		http.Error(w, "invalid reaction value", http.StatusBadRequest)
		return
	}

	err := h.reactionService.React(user.ID, req.TargetType, req.TargetID, req.Value)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
