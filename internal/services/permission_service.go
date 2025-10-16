package services

import (
	"fmt"
	"time"

	"github.com/madhu72/artifactsmanager/internal/db/models"
	"github.com/madhu72/artifactsmanager/internal/db/repositories"
	"github.com/madhu72/artifactsmanager/pkg/utils"
)

type PermissionService struct {
	permissionRepo *repositories.PermissionRepository
	artifactRepo   *repositories.ArtifactRepository
	blockchainSvc  *BlockchainService
	groupRepo      *repositories.GroupRepository
}

func NewPermissionService(
	permissionRepo *repositories.PermissionRepository,
	artifactRepo *repositories.ArtifactRepository,
	blockchainSvc *BlockchainService,
	groupRepo *repositories.GroupRepository,
) *PermissionService {
	return &PermissionService{
		permissionRepo: permissionRepo,
		artifactRepo:   artifactRepo,
		blockchainSvc:  blockchainSvc,
		groupRepo:      groupRepo,
	}
}

// GrantPermission grants a permission to a user for an artifact
func (s *PermissionService) GrantPermission(artifactID, userID, grantedBy, permissionType string, expiresAt int64) (*models.ArtifactPermission, error) {
	// Verify artifact exists
	artifact, err := s.artifactRepo.GetByID(artifactID)
	if err != nil {
		return nil, fmt.Errorf("artifact not found: %w", err)
	}

	// Verify grantor is the creator
	if artifact.CreatorID != grantedBy {
		return nil, fmt.Errorf("only creator can grant permissions")
	}

	// Check if permission already exists
	existing, _ := s.permissionRepo.GetUserPermissionForArtifact(artifactID, userID)
	if existing != nil {
		// Update existing permission
		existing.Permission = permissionType
		if expiresAt > 0 {
			expiryTime := time.Unix(expiresAt, 0)
			existing.ExpiresAt = &expiryTime
		} else {
			existing.ExpiresAt = nil
		}
		if err := s.permissionRepo.Update(existing); err != nil {
			return nil, fmt.Errorf("failed to update permission: %w", err)
		}
		return existing, nil
	}

	// Create new permission
	var expiryTimePtr *time.Time
	if expiresAt > 0 {
		expiryTime := time.Unix(expiresAt, 0)
		expiryTimePtr = &expiryTime
	}

	permission := &models.ArtifactPermission{
		ID:         utils.GenerateID(),
		ArtifactID: artifactID,
		UserID:     userID,
		Permission: permissionType,
		GrantedBy:  grantedBy,
		GrantedAt:  time.Now(),
		ExpiresAt:  expiryTimePtr,
	}

	if err := s.permissionRepo.Create(permission); err != nil {
		return nil, fmt.Errorf("failed to grant permission: %w", err)
	}

	// Add blockchain block for sharing action
	blockMetadata := map[string]interface{}{
		"shared_with":   userID,
		"permission":    permissionType,
		"granted_by":    grantedBy,
		"permission_id": permission.ID,
	}

	_, err = s.blockchainSvc.AddBlock(artifactID, models.ActionShare, grantedBy, artifact.CurrentHash, "", blockMetadata)
	if err != nil {
		// Log error but don't fail the permission creation
		fmt.Printf("Warning: Failed to add blockchain block for share action: %v\n", err)
	}

	return permission, nil
}

// RevokePermission revokes a user's permission for an artifact
func (s *PermissionService) RevokePermission(artifactID, userID, revokedBy string) error {
	// Verify artifact exists
	artifact, err := s.artifactRepo.GetByID(artifactID)
	if err != nil {
		return fmt.Errorf("artifact not found: %w", err)
	}

	// Verify revoker is the creator
	if artifact.CreatorID != revokedBy {
		return fmt.Errorf("only creator can revoke permissions")
	}

	// Find and delete permission
	permission, err := s.permissionRepo.GetUserPermissionForArtifact(artifactID, userID)
	if err != nil {
		return fmt.Errorf("permission not found: %w", err)
	}

	if err := s.permissionRepo.Delete(artifactID, permission.ID); err != nil {
		return fmt.Errorf("failed to revoke permission: %w", err)
	}

	// Add blockchain block for revoke action
	blockMetadata := map[string]interface{}{
		"revoked_user":  userID,
		"permission":    permission.Permission,
		"revoked_by":    revokedBy,
		"permission_id": permission.ID,
	}

	_, err = s.blockchainSvc.AddBlock(artifactID, models.ActionRevoke, revokedBy, artifact.CurrentHash, "", blockMetadata)
	if err != nil {
		// Log error but don't fail the revocation
		fmt.Printf("Warning: Failed to add blockchain block for revoke action: %v\n", err)
	}

	return nil
}

// GetArtifactPermissions retrieves all permissions for an artifact
func (s *PermissionService) GetArtifactPermissions(artifactID string) ([]*models.ArtifactPermission, error) {
	permissions, err := s.permissionRepo.GetByArtifact(artifactID)
	if err != nil {
		return nil, fmt.Errorf("failed to get permissions: %w", err)
	}

	// Filter out expired permissions
	active := make([]*models.ArtifactPermission, 0)
	now := time.Now()
	for _, perm := range permissions {
		if perm.ExpiresAt == nil || perm.ExpiresAt.After(now) {
			active = append(active, perm)
		}
	}

	return active, nil
}

// GetUserPermissions retrieves all artifacts a user has access to
func (s *PermissionService) GetUserPermissions(userID string) ([]*models.ArtifactPermission, error) {
	permissions, err := s.permissionRepo.GetByUser(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get permissions: %w", err)
	}

	// Filter out expired permissions
	active := make([]*models.ArtifactPermission, 0)
	now := time.Now()
	for _, perm := range permissions {
		if perm.ExpiresAt == nil || perm.ExpiresAt.After(now) {
			active = append(active, perm)
		}
	}

	return active, nil
}

// CheckPermission checks if a user has a specific permission for an artifact
func (s *PermissionService) CheckPermission(artifactID, userID, requiredPermission string) (bool, error) {
	// Check if user is the creator
	artifact, err := s.artifactRepo.GetByID(artifactID)
	if err != nil {
		return false, fmt.Errorf("artifact not found: %w", err)
	}

	// Creators have all permissions
	if artifact.CreatorID == userID {
		return true, nil
	}

	// Check explicit permission
	permission, err := s.permissionRepo.GetUserPermissionForArtifact(artifactID, userID)
	if err != nil {
		return false, nil // No permission found
	}

	// Check if permission is expired
	if permission.ExpiresAt != nil && permission.ExpiresAt.Before(time.Now()) {
		return false, nil
	}

	// Check permission type
	switch requiredPermission {
	case "VIEW":
		return permission.Permission == "VIEW" || permission.Permission == "COMMENT" || permission.Permission == "PROPOSE_CHANGE", nil
	case "COMMENT":
		return permission.Permission == "COMMENT" || permission.Permission == "PROPOSE_CHANGE", nil
	case "PROPOSE_CHANGE":
		return permission.Permission == "PROPOSE_CHANGE", nil
	default:
		return false, nil
	}
}

// GetSharedArtifacts retrieves all artifacts shared with a user
func (s *PermissionService) GetSharedArtifacts(userID string) ([]*models.Artifact, error) {
	permissions, err := s.GetUserPermissions(userID)
	if err != nil {
		return nil, err
	}

	artifacts := make([]*models.Artifact, 0)
	for _, perm := range permissions {
		artifact, err := s.artifactRepo.GetByID(perm.ArtifactID)
		if err != nil {
			continue
		}
		artifacts = append(artifacts, artifact)
	}

	return artifacts, nil
}

// ShareWithGroup grants permissions to all members of a group
func (s *PermissionService) ShareWithGroup(artifactID, groupID, grantedBy, permissionType string, expiresAt int64) (int, error) {
	// Verify artifact exists
	artifact, err := s.artifactRepo.GetByID(artifactID)
	if err != nil {
		return 0, fmt.Errorf("artifact not found: %w", err)
	}

	// Verify grantor is the creator
	if artifact.CreatorID != grantedBy {
		return 0, fmt.Errorf("only creator can grant permissions")
	}

	// Get group
	group, err := s.groupRepo.GetByID(groupID)
	if err != nil {
		return 0, fmt.Errorf("group not found: %w", err)
	}

	// Grant permission to each group member
	successCount := 0
	for _, memberID := range group.Members {
		// Skip if member is the creator (they already have all permissions)
		if memberID == artifact.CreatorID {
			continue
		}

		_, err := s.GrantPermission(artifactID, memberID, grantedBy, permissionType, expiresAt)
		if err != nil {
			// Log error but continue with other members
			fmt.Printf("Warning: Failed to grant permission to user %s: %v\n", memberID, err)
			continue
		}
		successCount++
	}

	// Add blockchain block for group sharing action
	blockMetadata := map[string]interface{}{
		"shared_with_group": groupID,
		"group_name":        group.Name,
		"permission":        permissionType,
		"granted_by":        grantedBy,
		"members_count":     len(group.Members),
		"success_count":     successCount,
	}

	_, err = s.blockchainSvc.AddBlock(artifactID, models.ActionShare, grantedBy, artifact.CurrentHash, "", blockMetadata)
	if err != nil {
		// Log error but don't fail the operation
		fmt.Printf("Warning: Failed to add blockchain block for group share action: %v\n", err)
	}

	return successCount, nil
}
