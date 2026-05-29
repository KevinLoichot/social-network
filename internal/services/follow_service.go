package services

import "social-network/internal/domain"

type followService struct {
	repo         domain.FollowRepository
	userRepo     domain.UserRepository
	notifService domain.NotificationService
}

// NewFollowService creates a followService backed by the given repositories.
func NewFollowService(repo domain.FollowRepository, userRepo domain.UserRepository, notifService domain.NotificationService) domain.FollowService {
	return &followService{repo: repo, userRepo: userRepo, notifService: notifService}
}

// Follow creates a follow relationship.
// If target profile is public → status accepted directly.
// If target profile is private → status pending (follow request).
func (s *followService) Follow(followerID, followingID int64) error {
	existing, err := s.repo.GetByIDs(followerID, followingID)
	if err != nil {
		return err
	}
	if existing != nil {
		return nil // already following or pending
	}

	target, err := s.userRepo.GetByID(followingID)
	if err != nil || target == nil {
		return err
	}

	status := "accepted"
	if !target.IsPublic {
		status = "pending"
	}

	if err := s.repo.Create(&domain.Follow{
		FollowerID:  followerID,
		FollowingID: followingID,
		Status:      status,
	}); err != nil {
		return err
	}

	// Notify the target user only if it's a follow request (private profile)
	if status == "pending" {
		_ = s.notifService.Notify(followingID, "follow_request", followerID)
	}
	return nil
}

// Unfollow removes a follow relationship (followerID must own the follow row).
func (s *followService) Unfollow(followerID, followID int64) error {
	follow, err := s.repo.GetByID(followID)
	if err != nil || follow == nil {
		return err
	}
	if follow.FollowerID != followerID {
		return nil // not owner
	}
	return s.repo.Delete(followID)
}

// AcceptFollow accepts a pending follow request (only the target user can accept).
func (s *followService) AcceptFollow(followID, targetUserID int64) error {
	follow, err := s.repo.GetByID(followID)
	if err != nil || follow == nil {
		return err
	}
	if follow.FollowingID != targetUserID {
		return nil // not the target
	}
	return s.repo.UpdateStatus(followID, "accepted")
}

// DeclineFollow deletes a pending follow request (only the target user can decline).
func (s *followService) DeclineFollow(followID, targetUserID int64) error {
	follow, err := s.repo.GetByID(followID)
	if err != nil || follow == nil {
		return err
	}
	if follow.FollowingID != targetUserID {
		return nil // not the target
	}
	return s.repo.Delete(followID)
}

// GetFollowers returns all accepted followers of userID.
func (s *followService) GetFollowers(userID int64) ([]domain.Follow, error) {
	return s.repo.GetFollowers(userID)
}

// GetFollowing returns all accepted users that userID follows.
func (s *followService) GetFollowing(userID int64) ([]domain.Follow, error) {
	return s.repo.GetFollowing(userID)
}

// IsFollowing returns true if followerID follows followingID (accepted).
func (s *followService) IsFollowing(followerID, followingID int64) (bool, error) {
	return s.repo.IsFollowing(followerID, followingID)
}
