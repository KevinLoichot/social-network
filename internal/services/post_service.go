package services

import (
	"fmt"
	"social-network/internal/domain"
)

type postService struct {
	postRepo        domain.PostRepository
	reactionService domain.ReactionService
}

// NewPostService creates a postService with the given post repository and reaction service.
func NewPostService(
	postRepo domain.PostRepository,
	reactionService domain.ReactionService) domain.PostService {
	return &postService{
		postRepo:        postRepo,
		reactionService: reactionService,
	}
}

// hydrateReactions fetches and attaches like/dislike counts to a slice of posts.
func (s *postService) hydrateReactions(posts []domain.Post) error {
	if len(posts) == 0 {
		return nil
	}

	var ids []int64
	for _, p := range posts {
		ids = append(ids, p.ID)
	}

	counts, err := s.reactionService.CountByTargets(
		domain.TargetPost,
		ids,
	)
	if err != nil {
		return err
	}

	for i := range posts {
		if count, ok := counts[posts[i].ID]; ok {
			posts[i].Likes = count.Likes
			posts[i].Dislikes = count.Dislikes
		}
	}

	return nil
}

// GetAll returns all posts with their reaction counts.
func (s *postService) GetAll() ([]domain.Post, error) {
	posts, err := s.postRepo.GetAll()
	if err != nil {
		return nil, err
	}

	if err := s.hydrateReactions(posts); err != nil {
		return nil, err
	}

	return posts, nil
}

// GetByID returns a single post with its reaction counts.
func (s *postService) GetByID(id int64) (*domain.Post, error) {
	post, err := s.postRepo.GetByID(id)
	if err != nil || post == nil {
		return post, err
	}

	counts, err := s.reactionService.CountByTargets(
		domain.TargetPost,
		[]int64{post.ID},
	)
	if err != nil {
		return nil, err
	}

	if count, ok := counts[post.ID]; ok {
		post.Likes = count.Likes
		post.Dislikes = count.Dislikes
	}

	return post, nil
}

// GetMyPosts returns all posts created by the given user, with reaction counts.
func (s *postService) GetMyPosts(userID int64) ([]domain.Post, error) {
	posts, err := s.postRepo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}

	if err := s.hydrateReactions(posts); err != nil {
		return nil, err
	}

	return posts, nil
}

// GetByCategory returns all posts in the given category, with reaction counts.
func (s *postService) GetByCategory(name string) ([]domain.Post, error) {
	posts, err := s.postRepo.GetByCategory(name)
	if err != nil {
		return nil, err
	}

	if err := s.hydrateReactions(posts); err != nil {
		return nil, err
	}

	return posts, nil
}

// GetMyLikedPosts returns all posts liked by the given user, with reaction counts.
func (s *postService) GetMyLikedPosts(userID int64) ([]domain.Post, error) {
	posts, err := s.postRepo.GetLikedByUser(userID)
	if err != nil {
		return nil, err
	}

	if err := s.hydrateReactions(posts); err != nil {
		return nil, err
	}

	return posts, nil
}

// Create validates inputs and inserts a new post linked to the given categories.
func (s *postService) Create(title, content string, userID int64, categories []int64) error {
	if title == "" {
		return fmt.Errorf("title cannot be empty")
	}
	if content == "" {
		return fmt.Errorf("content cannot be empty")
	}

	return s.postRepo.Insert(title, content, userID, categories)
}
