package services

import (
	"errors"
	"social-network/internal/domain"
)

type groupMessageService struct {
	repo      domain.GroupMessageRepository
	groupRepo domain.GroupRepository
}

// NewGroupMessageService creates a groupMessageService backed by the given repositories.
func NewGroupMessageService(repo domain.GroupMessageRepository, groupRepo domain.GroupRepository) domain.GroupMessageService {
	return &groupMessageService{repo: repo, groupRepo: groupRepo}
}

// Send persists a group message after verifying the sender is an accepted group member.
func (s *groupMessageService) Send(groupID, senderID int64, content string) (*domain.GroupMessage, error) {
	ok, err := s.groupRepo.IsMember(groupID, senderID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New("only group members can send messages")
	}
	msg := &domain.GroupMessage{
		GroupID:  groupID,
		SenderID: senderID,
		Content:  content,
	}
	if err := s.repo.Save(msg); err != nil {
		return nil, err
	}
	return msg, nil
}

// GetHistory returns paginated messages for a group.
func (s *groupMessageService) GetHistory(groupID int64, limit, offset int) ([]domain.GroupMessage, error) {
	return s.repo.GetByGroupID(groupID, limit, offset)
}
