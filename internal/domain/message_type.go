package domain

// Message represents a private message between two users.
type Message struct {
	ID             int64  `json:"id"`
	SenderID       int64  `json:"senderId"`
	SenderUsername string `json:"senderUsername"`
	ReceiverID     int64  `json:"receiverId"`
	Content        string `json:"content"`
	CreatedAt      string `json:"createdAt"`
}

// ConversationSummary holds the last message time and unread count for one conversation.
type ConversationSummary struct {
	OtherUserID   int64  `json:"otherUserId"`
	LastMessageAt string `json:"lastMessageAt"`
	UnreadCount   int    `json:"unreadCount"`
}

// MessageRepository defines the data access interface for private messages.
type MessageRepository interface {
	Save(msg *Message) error
	GetConversation(userA, userB int64, limit, offset int) ([]Message, error)
	GetConversationSummaries(userID int64) ([]ConversationSummary, error)
	MarkAsRead(receiverID, senderID int64) error
}

// MessageService defines the business logic interface for private messages.
type MessageService interface {
	Send(senderID, receiverID int64, content string) (*Message, error)
	GetConversation(userA, userB int64, limit, offset int) ([]Message, error)
	GetConversationSummaries(userID int64) ([]ConversationSummary, error)
	MarkConversationAsRead(receiverID, senderID int64) error
}
