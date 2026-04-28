package api

import (
	"encoding/json"
	"social-network/internal/domain"
	"social-network/internal/middleware"
	"net/http"
	"strconv"
)

type PostHandler struct {
	postService domain.PostService
}

// NewPostHandler creates a PostHandler with the given post service.
func NewPostHandler(ps domain.PostService) *PostHandler {
	return &PostHandler{
		postService: ps,
	}
}

/*
HandlePosts is the main route handler for /api/posts.
GET  /api/posts        → all posts
GET  /api/posts?id=1   → single post by ID
POST /api/posts        → create a post
*/
func (h *PostHandler) HandlePosts(w http.ResponseWriter, r *http.Request) {

	switch r.Method {

	case http.MethodGet:
		h.handleGet(w, r)

	case http.MethodPost:
		h.handleCreate(w, r)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleGet routes GET /api/posts to the appropriate handler based on query params.
func (h *PostHandler) handleGet(w http.ResponseWriter, r *http.Request) {

	// ?id=xx → get post by ID
	if idStr := r.URL.Query().Get("id"); idStr != "" {

		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}

		post, err := h.postService.GetByID(id)
		if err != nil || post == nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}

		writeJSON(w, post)
		return
	}

	// ?category=xx → filter by category name
	if category := r.URL.Query().Get("category"); category != "" {

		posts, err := h.postService.GetByCategory(category)
		if err != nil {
			http.Error(w, "error fetching posts", http.StatusInternalServerError)
			return
		}

		writeJSON(w, posts)
		return
	}

	// ?mine=true → posts created by the authenticated user
	if r.URL.Query().Get("mine") == "true" {

		user, ok := middleware.GetUserFromContext(r.Context())
		if !ok || user == nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		posts, err := h.postService.GetMyPosts(user.ID)
		if err != nil {
			http.Error(w, "error fetching posts", http.StatusInternalServerError)
			return
		}

		writeJSON(w, posts)
		return
	}

	// ?liked=true → posts liked by the authenticated user
	if r.URL.Query().Get("liked") == "true" {

		user, ok := middleware.GetUserFromContext(r.Context())
		if !ok || user == nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		posts, err := h.postService.GetMyLikedPosts(user.ID)
		if err != nil {
			http.Error(w, "error fetching posts", http.StatusInternalServerError)
			return
		}

		writeJSON(w, posts)
		return
	}

	// Default → return all posts
	posts, err := h.postService.GetAll()
	if err != nil {
		http.Error(w, "error fetching posts", http.StatusInternalServerError)
		return
	}

	writeJSON(w, posts)
}

// handleCreate handles POST /api/posts — creates a new post for the authenticated user.
func (h *PostHandler) handleCreate(w http.ResponseWriter, r *http.Request) {

	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok || user == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		Title      string  `json:"title"`
		Content    string  `json:"content"`
		Categories []int64 `json:"categories"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	err := h.postService.Create(
		req.Title,
		req.Content,
		user.ID,
		req.Categories,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "created"})
}

// writeJSON sets Content-Type to JSON and encodes data to the response writer.
func writeJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
