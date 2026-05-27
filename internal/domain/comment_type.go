package domain

import "time"

// Comment represents a reply to a forum post.
type Comment struct {
	ID        int64     `json:"id"`
	PostID    int64     `json:"postId"`
	Content   string    `json:"content"`
	UserName  string    `json:"userName"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	ImagePath string    `json:"imagePath"` // optional image
	Likes     int       `json:"likes"`
	Dislikes  int       `json:"dislikes"`
}

// CommentRepository defines the data access interface for comments.
type CommentRepository interface {
	GetByPostID(postID int64) ([]Comment, error)
	Insert(postID int64, content, imagePath string, userID int64) error
}

// CommentService defines the business logic interface for comments.
type CommentService interface {
	GetByPostID(postID int64) ([]Comment, error)
	Create(postID int64, content, imagePath string, userID int64) error
}
