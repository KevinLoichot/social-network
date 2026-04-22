package api

import (
	"encoding/json"
	"forum/internal/domain"
	"net/http"
)

type CategoryHandler struct {
	categoryService domain.CategoryService
}

// NewCategoryHandler creates a CategoryHandler with the given category service.
func NewCategoryHandler(cs domain.CategoryService) *CategoryHandler {
	return &CategoryHandler{
		categoryService: cs,
	}
}

/*
HandleCategories is the main route handler for /api/categories.
GET  /api/categories → list all categories
POST /api/categories → create a category
*/
func (h *CategoryHandler) HandleCategories(w http.ResponseWriter, r *http.Request) {

	switch r.Method {

	case http.MethodGet:
		categories, err := h.categoryService.GetAll()
		if err != nil {
			http.Error(w, "error fetching categories", http.StatusInternalServerError)
			return
		}
		writeJSON(w, categories)

	case http.MethodPost:
		var req struct {
			Name string `json:"name"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}

		cat, err := h.categoryService.Create(req.Name)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.WriteHeader(http.StatusCreated)
		writeJSON(w, cat)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
