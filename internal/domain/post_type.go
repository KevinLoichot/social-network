package domain

import "time"

// Post represents a forum post.
type Post struct {
	ID         int64      `json:"id"`
	Title      string     `json:"title"`
	Content    string     `json:"content"`
	UserName   string     `json:"userName"`
	CreatedAt  time.Time  `json:"createdAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
	Categories []Category `json:"categories"`
	Likes      int        `json:"likes"`
	Dislikes   int        `json:"dislikes"`
}

// PostRepository defines the data access interface for posts.
type PostRepository interface {
	GetAll() ([]Post, error)
	GetByID(id int64) (*Post, error)

	GetByUserID(userID int64) ([]Post, error)
	GetByCategory(name string) ([]Post, error)
	GetLikedByUser(userID int64) ([]Post, error)

	Insert(title, content string, userID int64, categories []int64) error
}

// PostService defines the business logic interface for posts.
type PostService interface {
	GetAll() ([]Post, error)
	GetByID(id int64) (*Post, error)

	GetMyPosts(userID int64) ([]Post, error)
	GetByCategory(name string) ([]Post, error)
	GetMyLikedPosts(userID int64) ([]Post, error)

	Create(title, content string, userID int64, categories []int64) error
}
