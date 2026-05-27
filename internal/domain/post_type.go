package domain

import "time"

// Post represents a social network post.
type Post struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	UserName  string    `json:"userName"`
	Privacy   string    `json:"privacy"`   // "public", "almost_private", "private"
	ImagePath string    `json:"imagePath"` // optional image
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	Likes     int       `json:"likes"`
	Dislikes  int       `json:"dislikes"`
}

// PostRepository defines the data access interface for posts.
type PostRepository interface {
	GetAll(requesterID int64) ([]Post, error)
	GetByID(id int64) (*Post, error)
	GetByUserID(userID int64) ([]Post, error)
	GetLikedByUser(userID int64) ([]Post, error)
	Insert(title, content, privacy, imagePath string, userID int64) (int64, error)
	AddAllowedUser(postID, userID int64) error
}

// PostService defines the business logic interface for posts.
type PostService interface {
	GetAll(requesterID int64) ([]Post, error)
	GetByID(id int64) (*Post, error)
	GetMyPosts(userID int64) ([]Post, error)
	GetMyLikedPosts(userID int64) ([]Post, error)
	Create(title, content, privacy, imagePath string, userID int64, allowedUserIDs []int64) error
}
