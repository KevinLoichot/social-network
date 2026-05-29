package api

import (
	"net/http"
	"strconv"

	"social-network/internal/domain"
	"social-network/internal/middleware"
)

// NotificationHandler handles notification-related routes.
type NotificationHandler struct {
	notifService domain.NotificationService
}

// NewNotificationHandler creates a NotificationHandler with the given notification service.
func NewNotificationHandler(ns domain.NotificationService) *NotificationHandler {
	return &NotificationHandler{notifService: ns}
}

// HandleGetUnread handles GET /api/notifications — returns unread notifications for the current user.
func (h *NotificationHandler) HandleGetUnread(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	notifs, err := h.notifService.GetUnread(user.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, notifs)
}

// HandleMarkRead handles POST /api/notifications/read?id=:id — marks a notification as read.
func (h *NotificationHandler) HandleMarkRead(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := h.notifService.MarkRead(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, map[string]string{"message": "notification marked as read"})
}
