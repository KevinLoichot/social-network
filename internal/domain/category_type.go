package domain

// Category represents a topic category used to classify posts.
type Category struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// CategoryRepository defines the data access interface for categories.
type CategoryRepository interface {
	GetAll() ([]Category, error)
	Create(name string) (int64, error)
	GetByPostID(postID int64) ([]Category, error)
}

// CategoryService defines the business logic interface for categories.
type CategoryService interface {
	GetAll() ([]Category, error)
	Create(name string) (*Category, error)
	GetByPostID(post_id int64) ([]Category, error)
}
