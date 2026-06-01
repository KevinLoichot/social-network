package services

import (
	"errors"
	"social-network/internal/domain"
)

type groupService struct {
	repo         domain.GroupRepository
	notifService domain.NotificationService
}

// NewGroupService creates a groupService backed by the given group repository.
func NewGroupService(repo domain.GroupRepository, notifService domain.NotificationService) domain.GroupService {
	return &groupService{repo: repo, notifService: notifService}
}

// CreateGroup creates a new group and auto-joins the creator as accepted member.
func (s *groupService) CreateGroup(title, description string, creatorID int64) error {
	if title == "" {
		return errors.New("title cannot be empty")
	}
	group := &domain.Group{
		Title:       title,
		Description: description,
		CreatorID:   creatorID,
	}
	if err := s.repo.Create(group); err != nil {
		return err
	}
	return s.repo.AddMember(group.ID, creatorID, 0, "accepted")
}

// GetGroup returns a group by ID.
func (s *groupService) GetGroup(id int64) (*domain.Group, error) {
	return s.repo.GetByID(id)
}

// GetGroups returns all groups.
func (s *groupService) GetGroups() ([]domain.Group, error) {
	return s.repo.GetAll()
}

// GetMembers returns all members of a group.
func (s *groupService) GetMembers(groupID int64) ([]domain.GroupMember, error) {
	return s.repo.GetMembers(groupID)
}

// InviteMember invites a user to a group (inviter must be an accepted member).
func (s *groupService) InviteMember(groupID, inviterID, targetUserID int64) error {
	ok, err := s.repo.IsMember(groupID, inviterID)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("only group members can invite")
	}
	if err := s.repo.AddMember(groupID, targetUserID, inviterID, "invited"); err != nil {
		return err
	}
	_ = s.notifService.Notify(targetUserID, "group_invitation", groupID)
	return nil
}

// RequestJoin lets a user request to join a group.
func (s *groupService) RequestJoin(groupID, userID int64) error {
	if err := s.repo.AddMember(groupID, userID, 0, "requested"); err != nil {
		return err
	}
	group, err := s.repo.GetByID(groupID)
	if err != nil || group == nil {
		return err
	}
	_ = s.notifService.Notify(group.CreatorID, "group_join_request", groupID)
	return nil
}

// AcceptMember accepts an invitation or join request.
// For join requests: only the group creator can accept.
// For invitations: only the invited user can accept.
func (s *groupService) AcceptMember(groupID, actorID, targetUserID int64) error {
	group, err := s.repo.GetByID(groupID)
	if err != nil || group == nil {
		return err
	}
	members, err := s.repo.GetMembers(groupID)
	if err != nil {
		return err
	}
	for _, m := range members {
		if m.UserID != targetUserID {
			continue
		}
		if m.Status == "requested" && group.CreatorID != actorID {
			return errors.New("only the group creator can accept join requests")
		}
		if m.Status == "invited" && actorID != targetUserID {
			return errors.New("only the invited user can accept an invitation")
		}
		return s.repo.UpdateMemberStatus(groupID, targetUserID, "accepted")
	}
	return errors.New("membership not found")
}

// DeclineMember declines or removes a pending invitation or join request.
func (s *groupService) DeclineMember(groupID, actorID, targetUserID int64) error {
	group, err := s.repo.GetByID(groupID)
	if err != nil || group == nil {
		return err
	}
	members, err := s.repo.GetMembers(groupID)
	if err != nil {
		return err
	}
	for _, m := range members {
		if m.UserID != targetUserID {
			continue
		}
		if m.Status == "requested" && group.CreatorID != actorID {
			return errors.New("only the group creator can decline join requests")
		}
		if m.Status == "invited" && actorID != targetUserID {
			return errors.New("only the invited user can decline an invitation")
		}
		return s.repo.RemoveMember(groupID, targetUserID)
	}
	return errors.New("membership not found")
}

// IsMember returns true if userID is an accepted member of groupID.
func (s *groupService) IsMember(groupID, userID int64) (bool, error) {
	return s.repo.IsMember(groupID, userID)
}
