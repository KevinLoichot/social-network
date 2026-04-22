package repositories

import (
	"database/sql"
	"forum/internal/domain"
)

type categoryRepository struct {
	db *sql.DB
}

// NewCategoryRepository creates a categoryRepository backed by the given database.
func NewCategoryRepository(db *sql.DB) domain.CategoryRepository {
	return &categoryRepository{db: db}
}

// GetAll returns all categories ordered alphabetically.
func (r *categoryRepository) GetAll() ([]domain.Category, error) {
	rows, err := r.db.Query(`
		SELECT id, name
		FROM categories
		ORDER BY name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []domain.Category
	for rows.Next() {
		var c domain.Category
		err := rows.Scan(&c.ID, &c.Name)
		if err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, nil
}

// Create inserts a new category and returns its auto-generated ID.
func (r *categoryRepository) Create(name string) (int64, error) {
	result, err := r.db.Exec(`
		INSERT INTO categories (name)
		VALUES (?)`, name)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}

// GetByPostID returns all categories associated with the given post.
func (r *categoryRepository) GetByPostID(postID int64) ([]domain.Category, error) {
	rows, err := r.db.Query(`
        SELECT c.id, c.name
        FROM categories c
        JOIN post_categories pc ON pc.category_id = c.id
        WHERE pc.post_id = ?`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []domain.Category
	for rows.Next() {
		var cat domain.Category
		if err := rows.Scan(&cat.ID, &cat.Name); err != nil {
			return nil, err
		}
		categories = append(categories, cat)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return categories, nil
}
