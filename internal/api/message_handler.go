package api

import (
	"social-network/internal/domain"
	"social-network/internal/middleware"
	"net/http"
	"strconv"
)

// MessageHandler handles HTTP requests for private messages.
type MessageHandler struct {
	messageService domain.MessageService
}

// NewMessageHandler creates a MessageHandler with the given message service.
func NewMessageHandler(ms domain.MessageService) *MessageHandler {
	return &MessageHandler{messageService: ms}
}

/*
HandleMessages handles GET /api/messages?with=userID&offset=N.
Returns the 10 most recent messages in a conversation, paginated by offset.
*/
func (h *MessageHandler) HandleMessages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok || user == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	withStr := r.URL.Query().Get("with")
	if withStr == "" {
		http.Error(w, "missing with parameter", http.StatusBadRequest)
		return
	}

	withID, err := strconv.ParseInt(withStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid with parameter", http.StatusBadRequest)
		return
	}

	offsetStr := r.URL.Query().Get("offset")
	offset := 0
	if offsetStr != "" {
		offset, err = strconv.Atoi(offsetStr)
		if err != nil {
			http.Error(w, "invalid offset", http.StatusBadRequest)
			return
		}
	}

	messages, err := h.messageService.GetConversation(user.ID, withID, 10, offset)
	if err != nil {
		http.Error(w, "error fetching messages", http.StatusInternalServerError)
		return
	}

	writeJSON(w, messages)
}

// HandleConversations handles GET /api/messages/conversations.
// Returns unread counts and last message timestamps for all conversations of the current user.
func (h *MessageHandler) HandleConversations(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok || user == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	summaries, err := h.messageService.GetConversationSummaries(user.ID)
	if err != nil {
		http.Error(w, "error fetching conversations", http.StatusInternalServerError)
		return
	}

	writeJSON(w, summaries)
}

/*
HandleMarkRead handles POST /api/messages/read?with=userID.
Marks all unread messages from the given user to the current user as read.
*/
func (h *MessageHandler) HandleMarkRead(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok || user == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	withStr := r.URL.Query().Get("with")
	if withStr == "" {
		http.Error(w, "missing with parameter", http.StatusBadRequest)
		return
	}

	withID, err := strconv.ParseInt(withStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid with parameter", http.StatusBadRequest)
		return
	}

	if err := h.messageService.MarkConversationAsRead(user.ID, withID); err != nil {
		http.Error(w, "error marking as read", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
