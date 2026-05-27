package services

import "social-network/internal/domain"

type followService struct {
	repo     domain.FollowRepository
	userRepo domain.UserRepository
}

// NewFollowService creates a followService backed by the given repositories.
func NewFollowService(repo domain.FollowRepository, userRepo domain.UserRepository) *followService {
	return &followService{repo: repo, userRepo: userRepo}
}
