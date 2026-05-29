package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"social-network/internal/domain"
	"social-network/internal/middleware"
)

// EventHandler handles event-related routes.
type EventHandler struct {
	eventService domain.EventService
}

// NewEventHandler creates an EventHandler with the given event service.
func NewEventHandler(es domain.EventService) *EventHandler {
	return &EventHandler{eventService: es}
}

// HandleCreateEvent handles POST /api/events — create an event in a group.
func (h *EventHandler) HandleCreateEvent(w http.ResponseWriter, r *http.Request) {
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
		GroupID     int64  `json:"groupId"`
		Title       string `json:"title"`
		Description string `json:"description"`
		EventDate   string `json:"eventDate"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if err := h.eventService.CreateEvent(req.GroupID, user.ID, req.Title, req.Description, req.EventDate); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	writeJSON(w, map[string]string{"message": "event created"})
}

// HandleGetGroupEvents handles GET /api/events?groupId=:id — list events for a group.
func (h *EventHandler) HandleGetGroupEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("groupId")
	if idStr == "" {
		http.Error(w, "missing groupId", http.StatusBadRequest)
		return
	}
	groupID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid groupId", http.StatusBadRequest)
		return
	}

	events, err := h.eventService.GetGroupEvents(groupID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, events)
}

// HandleRespond handles POST /api/events/respond — RSVP to an event.
func (h *EventHandler) HandleRespond(w http.ResponseWriter, r *http.Request) {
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
		EventID int64  `json:"eventId"`
		Option  string `json:"option"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if err := h.eventService.Respond(req.EventID, user.ID, req.Option); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeJSON(w, map[string]string{"message": "response recorded"})
}
