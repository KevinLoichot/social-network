package domain

// GroupMessage represents a message sent inside a group chat.
type GroupMessage struct {
	ID             int64  `json:"id"`
	GroupID        int64  `json:"groupId"`
	SenderID       int64  `json:"senderId"`
	SenderUsername string `json:"senderUsername"`
	Content        string `json:"content"`
	CreatedAt      string `json:"createdAt"`
}

// GroupMessageRepository defines the data access interface for group chat messages.
type GroupMessageRepository interface {
	Save(msg *GroupMessage) error
	GetByGroupID(groupID int64, limit, offset int) ([]GroupMessage, error)
}

// GroupMessageService defines the business logic interface for group chat messages.
type GroupMessageService interface {
	Send(groupID, senderID int64, content string) (*GroupMessage, error)
	GetHistory(groupID int64, limit, offset int) ([]GroupMessage, error)
}
