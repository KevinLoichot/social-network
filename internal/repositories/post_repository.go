package repositories

import (
	"database/sql"
	"social-network/internal/domain"
)

type postRepository struct {
	db *sql.DB
}

// NewPostRepository creates a postRepository backed by the given database.
func NewPostRepository(db *sql.DB) domain.PostRepository {
	return &postRepository{db: db}
}

// getCategoriesByPostID returns all categories associated with a post.
func (r *postRepository) getCategoriesByPostID(postID int64) ([]domain.Category, error) {
	rows, err := r.db.Query(`
		SELECT c.id, c.name
		FROM categories c
		JOIN post_categories pc ON pc.category_id = c.id
		WHERE pc.post_id = ?
	`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []domain.Category

	for rows.Next() {
		var c domain.Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}

	return categories, nil
}

// GetAll returns all posts ordered by creation date descending.
func (r *postRepository) GetAll() ([]domain.Post, error) {
	rows, err := r.db.Query(`
		SELECT
			p.id,
			p.title,
			p.content,
			u.username,
			p.created_at,
			p.updated_at
		FROM posts p
		JOIN users u ON p.user_id = u.id
		ORDER BY p.created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []domain.Post

	for rows.Next() {
		var p domain.Post
		err := rows.Scan(&p.ID,
			&p.Title,
			&p.Content,
			&p.UserName,
			&p.CreatedAt,
			&p.UpdatedAt)
		if err != nil {
			return nil, err
		}

		// Load associated categories
		p.Categories, err = r.getCategoriesByPostID(p.ID)
		if err != nil {
			return nil, err
		}

		posts = append(posts, p)
	}
	return posts, nil
}

// GetByID returns a single post by its ID, or nil if not found.
func (r *postRepository) GetByID(id int64) (*domain.Post, error) {
	var p domain.Post
	err := r.db.QueryRow(`
		SELECT
			p.id,
			p.title,
			p.content,
			p.created_at,
			p.updated_at,
			u.username
		FROM posts p
		JOIN users u ON p.user_id = u.id
		WHERE p.id = ?
	`, id).Scan(&p.ID, &p.Title, &p.Content, &p.CreatedAt, &p.UpdatedAt, &p.UserName)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	p.Categories, err = r.getCategoriesByPostID(p.ID)
	if err != nil {
		return nil, err
	}

	return &p, nil
}

// GetByUserID returns all posts created by the given user.
func (r *postRepository) GetByUserID(userID int64) ([]domain.Post, error) {
	rows, err := r.db.Query(`
		SELECT
			p.id,
			p.title,
			p.content,
			u.username,
			p.created_at,
			p.updated_at
		FROM posts p
		JOIN users u ON p.user_id = u.id
		WHERE p.user_id = ?
		ORDER BY p.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []domain.Post

	for rows.Next() {
		var p domain.Post
		err := rows.Scan(
			&p.ID,
			&p.Title,
			&p.Content,
			&p.UserName,
			&p.CreatedAt,
			&p.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		p.Categories, err = r.getCategoriesByPostID(p.ID)
		if err != nil {
			return nil, err
		}

		posts = append(posts, p)
	}

	return posts, nil
}

// GetByCategory returns all posts belonging to the given category name.
func (r *postRepository) GetByCategory(name string) ([]domain.Post, error) {
	rows, err := r.db.Query(`
		SELECT
			p.id,
			p.title,
			p.content,
			u.username,
			p.created_at,
			p.updated_at
		FROM posts p
		JOIN users u ON p.user_id = u.id
		JOIN post_categories pc ON pc.post_id = p.id
		JOIN categories c ON c.id = pc.category_id
		WHERE c.name = ?
		ORDER BY p.created_at DESC
	`, name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []domain.Post

	for rows.Next() {
		var p domain.Post
		err := rows.Scan(
			&p.ID,
			&p.Title,
			&p.Content,
			&p.UserName,
			&p.CreatedAt,
			&p.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		p.Categories, err = r.getCategoriesByPostID(p.ID)
		if err != nil {
			return nil, err
		}

		posts = append(posts, p)
	}

	return posts, nil
}

// GetLikedByUser returns all posts that the given user has liked.
func (r *postRepository) GetLikedByUser(userID int64) ([]domain.Post, error) {
	rows, err := r.db.Query(`
		SELECT DISTINCT
			p.id,
			p.title,
			p.content,
			u.username,
			p.created_at,
			p.updated_at
		FROM posts p
		JOIN users u ON p.user_id = u.id
		JOIN reactions r ON r.target_id = p.id
		WHERE r.user_id = ?
		  AND r.target_type = 'posts'
		  AND r.value = 1
		ORDER BY p.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []domain.Post

	for rows.Next() {
		var p domain.Post
		err := rows.Scan(
			&p.ID,
			&p.Title,
			&p.Content,
			&p.UserName,
			&p.CreatedAt,
			&p.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		p.Categories, err = r.getCategoriesByPostID(p.ID)
		if err != nil {
			return nil, err
		}

		posts = append(posts, p)
	}

	return posts, nil
}

// Insert creates a new post and links it to the given categories.
func (r *postRepository) Insert(title, content string, userID int64, categories []int64) error {
	result, err := r.db.Exec(`
		INSERT INTO posts (title, content, user_id, created_at, updated_at)
		VALUES (?, ?, ?, datetime('now'), datetime('now'))`,
		title, content, userID)
	if err != nil {
		return err
	}

	postID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	for _, catID := range categories {
		_, err = r.db.Exec(`
			INSERT INTO post_categories (post_id, category_id)
			VALUES (?, ?)`,
			postID, catID)
		if err != nil {
			return err
		}
	}
	return nil
}
