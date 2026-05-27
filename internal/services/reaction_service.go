package services

import (
	"social-network/internal/domain"
)

type reactionService struct {
	repo domain.ReactionRepository
}

// NewReactionService creates a reactionService backed by the given reaction repository.
func NewReactionService(repo domain.ReactionRepository) domain.ReactionService {
	return &reactionService{repo: repo}
}

// React creates or updates a like/dislike for the given user on the given target.
func (s *reactionService) React(userID int64, targetType domain.TargetType, targetID int64, value int) error {
	reaction := &domain.Reaction{
		Value:      value,
		TargetType: targetType,
		TargetID:   targetID,
		UserID:     userID,
	}
	return s.repo.CreateOrUpdate(reaction)
}

// RemoveReaction deletes the reaction of the given user on the given target.
func (s *reactionService) RemoveReaction(userID int64, targetType domain.TargetType, targetID int64) error {
	return s.repo.Delete(userID, targetType, targetID)
}

// GetReactions returns all reactions for the given target type and ID.
func (s *reactionService) GetReactions(targetType domain.TargetType, targetID int64) ([]domain.Reaction, error) {
	return s.repo.GetByTarget(targetType, targetID)
}

// CountByTargets returns aggregated like/dislike counts for a list of target IDs.
func (s *reactionService) CountByTargets(
	targetType domain.TargetType,
	ids []int64,
) (map[int64]domain.TargetReactionCount, error) {
	return s.repo.CountByTargets(targetType, ids)
}
