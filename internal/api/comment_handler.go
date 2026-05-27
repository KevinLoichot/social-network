package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"social-network/internal/domain"
	"social-network/internal/middleware"
)

type CommentHandler struct {
	commentService domain.CommentService
}

// NewCommentHandler creates a CommentHandler with the given comment service.
func NewCommentHandler(cs domain.CommentService) *CommentHandler {
	return &CommentHandler{
		commentService: cs,
	}
}

/*
HandleComments is the main route handler for /api/comments.
GET  /api/comments?post_id=1 → get all comments for a post
POST /api/comments            → create a comment
*/
func (h *CommentHandler) HandleComments(w http.ResponseWriter, r *http.Request) {
	switch r.Method {

	case http.MethodGet:
		h.handleGet(w, r)

	case http.MethodPost:
		h.handleCreate(w, r)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleGet returns all comments for the post identified by ?post_id=.
func (h *CommentHandler) handleGet(w http.ResponseWriter, r *http.Request) {

	postIDStr := r.URL.Query().Get("post_id")
	if postIDStr == "" {
		http.Error(w, "missing post_id", http.StatusBadRequest)
		return
	}

	postID, err := strconv.ParseInt(postIDStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid post_id", http.StatusBadRequest)
		return
	}

	comments, err := h.commentService.GetByPostID(postID)
	if err != nil {
		log.Println("❌ GetByPostID error:", err)
		http.Error(w, "error fetching comments", http.StatusInternalServerError)
		return
	}

	writeJSON(w, comments)
}

// handleCreate handles POST /api/comments — creates a new comment (multipart/form-data).
func (h *CommentHandler) handleCreate(w http.ResponseWriter, r *http.Request) {

	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok || user == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "invalid form data", http.StatusBadRequest)
		return
	}

	postIDStr := r.FormValue("post_id")
	content := r.FormValue("content")

	postID, err := strconv.ParseInt(postIDStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid post_id", http.StatusBadRequest)
		return
	}

	imagePath, err := saveUploadedFile(r, "image", "./web/img/comments", imageExts)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.commentService.Create(postID, content, imagePath, user.ID); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "created"})
}
