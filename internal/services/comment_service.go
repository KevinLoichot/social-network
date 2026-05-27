package services

import (
	"fmt"
	"social-network/internal/domain"
)

type commentService struct {
	commentRepo     domain.CommentRepository
	reactionService domain.ReactionService
}

// NewCommentService creates a commentService with the given comment repository and reaction service.
func NewCommentService(
	commentRepo domain.CommentRepository,
	reactionService domain.ReactionService) domain.CommentService {
	return &commentService{
		commentRepo:     commentRepo,
		reactionService: reactionService,
	}
}

// hydrateReactions fetches and attaches like/dislike counts to a slice of comments.
func (s *commentService) hydrateReactions(comments []domain.Comment) error {
	if len(comments) == 0 {
		return nil
	}

	var ids []int64
	for _, c := range comments {
		ids = append(ids, c.ID)
	}

	counts, err := s.reactionService.CountByTargets(
		domain.TargetComment,
		ids,
	)
	if err != nil {
		return err
	}

	for i := range comments {
		if count, ok := counts[comments[i].ID]; ok {
			comments[i].Likes = count.Likes
			comments[i].Dislikes = count.Dislikes
		}
	}

	return nil
}

// GetByPostID returns all comments for the given post with their reaction counts.
func (s *commentService) GetByPostID(postID int64) ([]domain.Comment, error) {
	comments, err := s.commentRepo.GetByPostID(postID)
	if err != nil {
		return nil, err
	}

	if err := s.hydrateReactions(comments); err != nil {
		return nil, err
	}

	return comments, nil
}

// Create validates inputs and inserts a new comment with an optional image.
func (s *commentService) Create(postID int64, content, imagePath string, userID int64) error {
	if content == "" {
		return fmt.Errorf("content cannot be empty")
	}
	if postID <= 0 {
		return fmt.Errorf("invalid post id")
	}

	return s.commentRepo.Insert(postID, content, imagePath, userID)
}
