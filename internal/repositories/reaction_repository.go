package repositories

import (
	"database/sql"
	"fmt"
	"social-network/internal/domain"
	"strings"
)

type reactionRepository struct {
	db *sql.DB
}

// NewReactionRepository creates a reactionRepository backed by the given database.
func NewReactionRepository(db *sql.DB) domain.ReactionRepository {
	return &reactionRepository{db: db}
}

// CreateOrUpdate inserts a reaction or updates its value if one already exists for the same target and user.
func (r *reactionRepository) CreateOrUpdate(reaction *domain.Reaction) error {
	_, err := r.db.Exec(`
		INSERT INTO reactions (value, target_type, target_id, user_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, datetime('now'), datetime('now'))
		ON CONFLICT(target_type, target_id, user_id)
		DO UPDATE SET value=excluded.value, updated_at= datetime('now')
	`, reaction.Value, reaction.TargetType, reaction.TargetID, reaction.UserID)
	return err
}

// Delete removes the reaction of the given user on the given target.
func (r *reactionRepository) Delete(userID int64, targetType domain.TargetType, targetID int64) error {
	_, err := r.db.Exec(`
		DELETE FROM reactions WHERE user_id=? AND target_type=? AND target_id=?
	`, userID, targetType, targetID)
	return err
}

// GetByTarget returns all reactions for the given target type and ID.
func (r *reactionRepository) GetByTarget(targetType domain.TargetType, targetID int64) ([]domain.Reaction, error) {
	rows, err := r.db.Query(`
		SELECT id, value, target_type, target_id, user_id, created_at, updated_at
		FROM reactions WHERE target_type=? AND target_id=?
	`, targetType, targetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reactions []domain.Reaction
	for rows.Next() {
		var rec domain.Reaction
		if err := rows.Scan(&rec.ID, &rec.Value, &rec.TargetType, &rec.TargetID, &rec.UserID, &rec.CreatedAt, &rec.UpdatedAt); err != nil {
			return nil, err
		}
		reactions = append(reactions, rec)
	}
	return reactions, nil
}

/*
CountByTargets returns like and dislike counts for a list of target IDs of the same type.
Results are keyed by target ID.
*/
func (r *reactionRepository) CountByTargets(
	targetType domain.TargetType,
	ids []int64,
) (map[int64]domain.TargetReactionCount, error) {

	if len(ids) == 0 {
		return map[int64]domain.TargetReactionCount{}, nil
	}

	// Build SQL placeholders: (?, ?, ?, ...)
	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids)+1)

	args[0] = targetType

	for i, id := range ids {
		placeholders[i] = "?"
		args[i+1] = id
	}

	query := fmt.Sprintf(`
		SELECT
			target_id,
			SUM(CASE WHEN value = 1 THEN 1 ELSE 0 END) as likes,
			SUM(CASE WHEN value = -1 THEN 1 ELSE 0 END) as dislikes
		FROM reactions
		WHERE target_type = ?
		  AND target_id IN (%s)
		GROUP BY target_id
	`, strings.Join(placeholders, ","))

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[int64]domain.TargetReactionCount)

	for rows.Next() {
		var count domain.TargetReactionCount
		if err := rows.Scan(&count.TargetID, &count.Likes, &count.Dislikes); err != nil {
			return nil, err
		}
		result[count.TargetID] = count
	}

	return result, nil
}
