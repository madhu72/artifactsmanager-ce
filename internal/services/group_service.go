package services

import (
	"fmt"
	"time"

	"github.com/madhu72/artifactsmanager/internal/db/models"
	"github.com/madhu72/artifactsmanager/internal/db/repositories"
	"github.com/madhu72/artifactsmanager/pkg/utils"
)

type GroupService struct {
	groupRepo *repositories.GroupRepository
	userRepo  *repositories.UserRepository
}

func NewGroupService(groupRepo *repositories.GroupRepository, userRepo *repositories.UserRepository) *GroupService {
	return &GroupService{
		groupRepo: groupRepo,
		userRepo:  userRepo,
	}
}

// CreateGroup creates a new group
func (s *GroupService) CreateGroup(req *models.CreateGroupRequest, creatorID string) (*models.Group, error) {
	// Validate that creator exists
	_, err := s.userRepo.GetByID(creatorID)
	if err != nil {
		return nil, fmt.Errorf("creator not found")
	}

	// Create group
	group := &models.Group{
		ID:          utils.GenerateID(),
		Name:        req.Name,
		Description: req.Description,
		CreatorID:   creatorID,
		Members:     append([]string{creatorID}, req.Members...), // Creator is always a member
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.groupRepo.Create(group); err != nil {
		return nil, fmt.Errorf("failed to create group: %w", err)
	}

	return group, nil
}

// GetGroup retrieves a group by ID
func (s *GroupService) GetGroup(groupID string) (*models.Group, error) {
	return s.groupRepo.GetByID(groupID)
}

// UpdateGroup updates a group's information
func (s *GroupService) UpdateGroup(groupID string, req *models.UpdateGroupRequest, userID string) (*models.Group, error) {
	group, err := s.groupRepo.GetByID(groupID)
	if err != nil {
		return nil, err
	}

	// Only creator can update group
	if group.CreatorID != userID {
		return nil, fmt.Errorf("only group creator can update group")
	}

	// Update fields
	if req.Name != "" {
		group.Name = req.Name
	}
	if req.Description != "" {
		group.Description = req.Description
	}
	group.UpdatedAt = time.Now()

	if err := s.groupRepo.Update(group); err != nil {
		return nil, fmt.Errorf("failed to update group: %w", err)
	}

	return group, nil
}

// DeleteGroup deletes a group
func (s *GroupService) DeleteGroup(groupID string, userID string) error {
	group, err := s.groupRepo.GetByID(groupID)
	if err != nil {
		return err
	}

	// Only creator can delete group
	if group.CreatorID != userID {
		return fmt.Errorf("only group creator can delete group")
	}

	return s.groupRepo.Delete(groupID)
}

// GetUserGroups retrieves all groups created by or containing a user
func (s *GroupService) GetUserGroups(userID string) ([]*models.Group, error) {
	// Get groups created by user
	createdGroups, err := s.groupRepo.GetByCreator(userID)
	if err != nil {
		return nil, err
	}

	// Get groups where user is a member
	memberGroups, err := s.groupRepo.GetByMember(userID)
	if err != nil {
		return nil, err
	}

	// Merge and deduplicate
	groupMap := make(map[string]*models.Group)
	for _, group := range createdGroups {
		groupMap[group.ID] = group
	}
	for _, group := range memberGroups {
		groupMap[group.ID] = group
	}

	groups := make([]*models.Group, 0, len(groupMap))
	for _, group := range groupMap {
		groups = append(groups, group)
	}

	return groups, nil
}

// AddMember adds a user to a group
func (s *GroupService) AddMember(groupID string, memberID string, userID string) error {
	group, err := s.groupRepo.GetByID(groupID)
	if err != nil {
		return err
	}

	// Only creator can add members
	if group.CreatorID != userID {
		return fmt.Errorf("only group creator can add members")
	}

	// Check if user exists
	_, err = s.userRepo.GetByID(memberID)
	if err != nil {
		return fmt.Errorf("user not found")
	}

	// Check if already a member
	for _, existingMember := range group.Members {
		if existingMember == memberID {
			return fmt.Errorf("user is already a member")
		}
	}

	// Add member
	group.Members = append(group.Members, memberID)
	group.UpdatedAt = time.Now()

	return s.groupRepo.Update(group)
}

// RemoveMember removes a user from a group
func (s *GroupService) RemoveMember(groupID string, memberID string, userID string) error {
	group, err := s.groupRepo.GetByID(groupID)
	if err != nil {
		return err
	}

	// Only creator can remove members
	if group.CreatorID != userID {
		return fmt.Errorf("only group creator can remove members")
	}

	// Cannot remove creator
	if memberID == group.CreatorID {
		return fmt.Errorf("cannot remove group creator")
	}

	// Find and remove member
	newMembers := make([]string, 0, len(group.Members))
	found := false
	for _, existingMember := range group.Members {
		if existingMember == memberID {
			found = true
			continue
		}
		newMembers = append(newMembers, existingMember)
	}

	if !found {
		return fmt.Errorf("user is not a member")
	}

	group.Members = newMembers
	group.UpdatedAt = time.Now()

	return s.groupRepo.Update(group)
}

// IsMember checks if a user is a member of a group
func (s *GroupService) IsMember(groupID string, userID string) (bool, error) {
	return s.groupRepo.IsMember(groupID, userID)
}
