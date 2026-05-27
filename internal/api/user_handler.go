package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"social-network/internal/domain"
	"social-network/internal/middleware"
)

// UserHandler handles profile-related routes.
type UserHandler struct {
	userService   domain.UserService
	followService domain.FollowService
}

// NewUserHandler creates a UserHandler with the given user and follow services.
func NewUserHandler(us domain.UserService, fs domain.FollowService) *UserHandler {
	return &UserHandler{userService: us, followService: fs}
}

// profileResponse is the full profile payload (no password).
type profileResponse struct {
	ID          int64  `json:"id"`
	Username    string `json:"userName"`
	FirstName   string `json:"firstName"`
	LastName    string `json:"lastName"`
	DateOfBirth string `json:"dateOfBirth"`
	Avatar      string `json:"avatar"`
	Nickname    string `json:"nickname"`
	AboutMe     string `json:"aboutMe"`
	IsPublic    bool   `json:"isPublic"`
}

// basicProfileResponse is returned for private profiles the requester cannot access.
type basicProfileResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"userName"`
	Avatar   string `json:"avatar"`
	IsPublic bool   `json:"isPublic"`
}

// GetProfile handles GET /api/users/profile?id=:id
// Returns full profile if public, if the requester is the owner, or if the requester follows the target.
// Returns basic info only if the profile is private and requester is not a follower.
func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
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

	target, err := h.userService.GetByID(id)
	if err != nil || target == nil {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	requester, _ := middleware.GetUserFromContext(r.Context())
	isOwner := requester != nil && requester.ID == target.ID

	isFollower := false
	if requester != nil && !isOwner {
		isFollower, _ = h.followService.IsFollowing(requester.ID, target.ID)
	}

	if !target.IsPublic && !isOwner && !isFollower {
		writeJSON(w, basicProfileResponse{
			ID:       target.ID,
			Username: target.Username,
			Avatar:   target.Avatar,
			IsPublic: target.IsPublic,
		})
		return
	}

	writeJSON(w, profileResponse{
		ID:          target.ID,
		Username:    target.Username,
		FirstName:   target.FirstName,
		LastName:    target.LastName,
		DateOfBirth: target.DateOfBirth,
		Avatar:      target.Avatar,
		Nickname:    target.Nickname,
		AboutMe:     target.AboutMe,
		IsPublic:    target.IsPublic,
	})
}

// PatchPrivacy handles PATCH /api/users/privacy — toggles is_public for the authenticated user.
func (h *UserHandler) PatchPrivacy(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	requester, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		IsPublic bool `json:"isPublic"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if err := h.userService.UpdatePrivacy(requester.ID, req.IsPublic); err != nil {
		http.Error(w, "could not update privacy", http.StatusInternalServerError)
		return
	}

	writeJSON(w, map[string]bool{"isPublic": req.IsPublic})
}
