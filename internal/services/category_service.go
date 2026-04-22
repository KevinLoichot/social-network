package services

import (
	"fmt"
	"forum/internal/domain"
)

type categoryService struct {
	repo domain.CategoryRepository
}

// NewCategoryService creates a categoryService backed by the given category repository.
func NewCategoryService(repo domain.CategoryRepository) domain.CategoryService {
	return &categoryService{repo: repo}
}

// GetAll returns all categories.
func (s *categoryService) GetAll() ([]domain.Category, error) {
	return s.repo.GetAll()
}

// Create validates the name and inserts a new category.
func (s *categoryService) Create(name string) (*domain.Category, error) {
	if name == "" {
		return nil, fmt.Errorf("❌ the 'name' field can't be empty")
	}
	id, err := s.repo.Create(name)
	if err != nil {
		return nil, err
	}
	return &domain.Category{
		ID:   id,
		Name: name,
	}, nil
}

// GetByPostID returns all categories associated with the given post.
func (s *categoryService) GetByPostID(postID int64) ([]domain.Category, error) {
	return s.repo.GetByPostID(postID)
}
