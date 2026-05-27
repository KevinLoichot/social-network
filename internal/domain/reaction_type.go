package domain

import "time"

// TargetType identifies whether a reaction targets a post or a comment.
type TargetType string

const (
	TargetPost    TargetType = "posts"
	TargetComment TargetType = "comments"
)

// Reaction represents a like or dislike on a post or comment.
type Reaction struct {
	ID         int64      `json:"id"`
	Value      int        `json:"value"`
	CreatedAt  time.Time  `json:"createdAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
	TargetType TargetType `json:"targetType"`
	TargetID   int64      `json:"targetId"`
	UserID     int64      `json:"userId"`
}

// TargetReactionCount holds the aggregated like and dislike counts for a target.
type TargetReactionCount struct {
	TargetID int64 `json:"targetId"`
	Likes    int   `json:"likes"`
	Dislikes int   `json:"dislikes"`
}

// ReactionRepository defines the data access interface for reactions.
type ReactionRepository interface {
	CreateOrUpdate(r *Reaction) error
	Delete(userID int64, targetType TargetType, targetID int64) error
	GetByTarget(targetType TargetType, targetID int64) ([]Reaction, error)
	CountByTargets(targetType TargetType, ids []int64) (map[int64]TargetReactionCount, error)
}

// ReactionService defines the business logic interface for reactions.
type ReactionService interface {
	React(userID int64, targetType TargetType, targetID int64, value int) error
	RemoveReaction(userID int64, targetType TargetType, targetID int64) error
	GetReactions(targetType TargetType, targetID int64) ([]Reaction, error)
	CountByTargets(targetType TargetType, ids []int64) (map[int64]TargetReactionCount, error)
}
