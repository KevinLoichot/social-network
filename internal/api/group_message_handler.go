package api

import (
	"net/http"
	"strconv"

	"social-network/internal/domain"
	"social-network/internal/middleware"
)

// GroupMessageHandler handles group chat REST routes.
type GroupMessageHandler struct {
	groupMessageService domain.GroupMessageService
	groupService        domain.GroupService
}

// NewGroupMessageHandler creates a GroupMessageHandler with the given services.
func NewGroupMessageHandler(gms domain.GroupMessageService, gs domain.GroupService) *GroupMessageHandler {
	return &GroupMessageHandler{groupMessageService: gms, groupService: gs}
}

// HandleGetGroupMessages handles GET /api/groups/messages?group_id=:id — returns paginated group chat history.
func (h *GroupMessageHandler) HandleGetGroupMessages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	groupIDStr := r.URL.Query().Get("group_id")
	if groupIDStr == "" {
		http.Error(w, "missing group_id", http.StatusBadRequest)
		return
	}
	groupID, err := strconv.ParseInt(groupIDStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid group_id", http.StatusBadRequest)
		return
	}

	isMember, err := h.groupService.IsMember(groupID, user.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if !isMember {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	limitStr := r.URL.Query().Get("limit")
	limit := 50
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	offsetStr := r.URL.Query().Get("offset")
	offset := 0
	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	msgs, err := h.groupMessageService.GetHistory(groupID, limit, offset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, msgs)
}
