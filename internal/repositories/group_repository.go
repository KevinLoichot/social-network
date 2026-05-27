package repositories

import (
	"database/sql"
	"social-network/internal/domain"
)

type groupRepository struct {
	db *sql.DB
}

// NewGroupRepository creates a groupRepository backed by the given database.
func NewGroupRepository(db *sql.DB) domain.GroupRepository {
	return &groupRepository{db: db}
}

// Create inserts a new group and sets group.ID to the auto-generated primary key.
func (r *groupRepository) Create(group *domain.Group) error {
	res, err := r.db.Exec(
		`INSERT INTO groups (title, description, creator_id) VALUES (?, ?, ?)`,
		group.Title, nullableString(group.Description), group.CreatorID,
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	group.ID = id
	return nil
}

// GetByID returns a group by its primary key. Returns nil, nil if not found.
func (r *groupRepository) GetByID(id int64) (*domain.Group, error) {
	row := r.db.QueryRow(
		`SELECT id, title, COALESCE(description,''), creator_id, created_at FROM groups WHERE id = ?`, id,
	)
	g := &domain.Group{}
	err := row.Scan(&g.ID, &g.Title, &g.Description, &g.CreatorID, &g.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return g, nil
}

// GetAll returns all groups.
func (r *groupRepository) GetAll() ([]domain.Group, error) {
	rows, err := r.db.Query(
		`SELECT id, title, COALESCE(description,''), creator_id, created_at FROM groups ORDER BY created_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []domain.Group
	for rows.Next() {
		var g domain.Group
		if err := rows.Scan(&g.ID, &g.Title, &g.Description, &g.CreatorID, &g.CreatedAt); err != nil {
			return nil, err
		}
		groups = append(groups, g)
	}
	return groups, nil
}

// GetMembers returns all members of a group.
func (r *groupRepository) GetMembers(groupID int64) ([]domain.GroupMember, error) {
	rows, err := r.db.Query(
		`SELECT group_id, user_id, status, COALESCE(invited_by,0), created_at FROM group_members WHERE group_id = ?`,
		groupID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []domain.GroupMember
	for rows.Next() {
		var m domain.GroupMember
		if err := rows.Scan(&m.GroupID, &m.UserID, &m.Status, &m.InvitedBy, &m.CreatedAt); err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, nil
}

// AddMember inserts a new group_members row.
func (r *groupRepository) AddMember(groupID, userID, invitedBy int64, status string) error {
	_, err := r.db.Exec(
		`INSERT OR IGNORE INTO group_members (group_id, user_id, invited_by, status) VALUES (?, ?, ?, ?)`,
		groupID, userID, nullableInt(invitedBy), status,
	)
	return err
}

// UpdateMemberStatus changes the status of a group member.
func (r *groupRepository) UpdateMemberStatus(groupID, userID int64, status string) error {
	_, err := r.db.Exec(
		`UPDATE group_members SET status = ? WHERE group_id = ? AND user_id = ?`,
		status, groupID, userID,
	)
	return err
}

// RemoveMember deletes a group_members row.
func (r *groupRepository) RemoveMember(groupID, userID int64) error {
	_, err := r.db.Exec(
		`DELETE FROM group_members WHERE group_id = ? AND user_id = ?`,
		groupID, userID,
	)
	return err
}

// IsMember returns true if the user is an accepted member of the group.
func (r *groupRepository) IsMember(groupID, userID int64) (bool, error) {
	var count int
	err := r.db.QueryRow(
		`SELECT COUNT(*) FROM group_members WHERE group_id = ? AND user_id = ? AND status = 'accepted'`,
		groupID, userID,
	).Scan(&count)
	return count > 0, err
}

// nullableInt returns nil if i is 0, otherwise the int64 value.
func nullableInt(i int64) interface{} {
	if i == 0 {
		return nil
	}
	return i
}
