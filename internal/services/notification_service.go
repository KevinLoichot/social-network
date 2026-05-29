package services

import "social-network/internal/domain"

type notificationService struct {
	repo domain.NotificationRepository
}

// NewNotificationService creates a notificationService backed by the given repository.
func NewNotificationService(repo domain.NotificationRepository) domain.NotificationService {
	return &notificationService{repo: repo}
}

// Notify creates a new notification for the given user.
func (s *notificationService) Notify(userID int64, notifType string, refID int64) error {
	return s.repo.Create(&domain.Notification{
		UserID: userID,
		Type:   notifType,
		RefID:  refID,
	})
}

// GetUnread returns all unread notifications for a user.
func (s *notificationService) GetUnread(userID int64) ([]domain.Notification, error) {
	return s.repo.GetUnread(userID)
}

// MarkRead marks a notification as read.
func (s *notificationService) MarkRead(id int64) error {
	return s.repo.MarkRead(id)
}
