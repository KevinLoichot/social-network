package services

import "social-network/internal/domain"

type messageService struct {
	messageRepo domain.MessageRepository
}

// NewMessageService creates a messageService wired to the given message repository.
func NewMessageService(messageRepo domain.MessageRepository) domain.MessageService {
	return &messageService{messageRepo: messageRepo}
}

// Send creates and saves a new private message, then returns it with its generated ID and CreatedAt.
func (s *messageService) Send(senderID, receiverID int64, content string) (*domain.Message, error) {
	msg := &domain.Message{
		SenderID:   senderID,
		ReceiverID: receiverID,
		Content:    content,
	}

	err := s.messageRepo.Save(msg)
	if err != nil {
		return nil, err
	}

	return msg, nil
}

// GetConversation returns paginated messages between two users.
func (s *messageService) GetConversation(userA, userB int64, limit, offset int) ([]domain.Message, error) {
	return s.messageRepo.GetConversation(userA, userB, limit, offset)
}

// GetConversationSummaries returns unread counts and last message times for all conversations of a user.
func (s *messageService) GetConversationSummaries(userID int64) ([]domain.ConversationSummary, error) {
	return s.messageRepo.GetConversationSummaries(userID)
}

// MarkConversationAsRead marks all messages from senderID to receiverID as read.
func (s *messageService) MarkConversationAsRead(receiverID, senderID int64) error {
	return s.messageRepo.MarkAsRead(receiverID, senderID)
}