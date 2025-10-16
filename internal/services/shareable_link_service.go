package services

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/madhu72/artifactsmanager/internal/db/models"
	"github.com/madhu72/artifactsmanager/internal/db/repositories"
	"github.com/madhu72/artifactsmanager/pkg/utils"
)

type ShareableLinkService struct {
	linkRepo      *repositories.ShareableLinkRepository
	artifactRepo  *repositories.ArtifactRepository
	amendmentRepo *repositories.AmendmentRepository
	permissionSvc *PermissionService
}

func NewShareableLinkService(
	linkRepo *repositories.ShareableLinkRepository,
	artifactRepo *repositories.ArtifactRepository,
	amendmentRepo *repositories.AmendmentRepository,
	permissionSvc *PermissionService,
) *ShareableLinkService {
	return &ShareableLinkService{
		linkRepo:      linkRepo,
		artifactRepo:  artifactRepo,
		amendmentRepo: amendmentRepo,
		permissionSvc: permissionSvc,
	}
}

// GenerateToken generates a cryptographically secure random token
func (s *ShareableLinkService) GenerateToken() (string, error) {
	bytes := make([]byte, 32) // 32 bytes = 256 bits
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}

// CreateLink creates a new shareable download link
func (s *ShareableLinkService) CreateLink(
	artifactID string,
	amendmentID string,
	version int,
	userID string,
	expiresIn int64,
	maxDownloads int,
	description string,
) (*models.ShareableLink, error) {
	// Verify artifact exists
	artifact, err := s.artifactRepo.GetByID(artifactID)
	if err != nil {
		return nil, fmt.Errorf("artifact not found: %w", err)
	}

	// Check if user has permission to access this artifact
	if artifact.CreatorID != userID {
		hasPermission, err := s.permissionSvc.CheckPermission(artifactID, userID, "VIEW")
		if err != nil || !hasPermission {
			return nil, fmt.Errorf("user does not have permission to access this artifact")
		}
	}

	// If amendment ID is provided, verify it exists and belongs to this artifact
	if amendmentID != "" {
		amendment, err := s.amendmentRepo.GetByID(amendmentID)
		if err != nil {
			return nil, fmt.Errorf("amendment not found: %w", err)
		}
		if amendment.ArtifactID != artifactID {
			return nil, fmt.Errorf("amendment does not belong to this artifact")
		}
		// Only allow links for approved amendments
		if amendment.Status != "APPROVED" {
			return nil, fmt.Errorf("can only create links for approved amendments")
		}
	}

	// Generate secure token
	token, err := s.GenerateToken()
	if err != nil {
		return nil, err
	}

	// Calculate expiry time
	expiresAt := time.Now().Add(time.Duration(expiresIn) * time.Second)

	// Create link
	link := &models.ShareableLink{
		ID:           utils.GenerateID(),
		Token:        token,
		ArtifactID:   artifactID,
		AmendmentID:  amendmentID,
		Version:      version,
		CreatedBy:    userID,
		CreatedAt:    time.Now(),
		ExpiresAt:    expiresAt,
		MaxDownloads: maxDownloads,
		DownloadCount: 0,
		IsActive:     true,
		Description:  description,
	}

	if err := s.linkRepo.Create(link); err != nil {
		return nil, fmt.Errorf("failed to create shareable link: %w", err)
	}

	return link, nil
}

// GetLinkByToken retrieves a link and validates it can be used
func (s *ShareableLinkService) GetLinkByToken(token string) (*models.ShareableLink, error) {
	link, err := s.linkRepo.GetByToken(token)
	if err != nil {
		return nil, err
	}

	// Check if link can be used
	if !link.CanDownload() {
		if link.IsExpired() {
			return nil, fmt.Errorf("link has expired")
		}
		if link.IsMaxDownloadsReached() {
			return nil, fmt.Errorf("maximum downloads reached")
		}
		if !link.IsActive {
			return nil, fmt.Errorf("link is not active")
		}
	}

	return link, nil
}

// IncrementDownloadCount increments the download counter for a link
func (s *ShareableLinkService) IncrementDownloadCount(token string) error {
	link, err := s.linkRepo.GetByToken(token)
	if err != nil {
		return err
	}

	link.DownloadCount++

	// Deactivate link if max downloads reached
	if link.MaxDownloads > 0 && link.DownloadCount >= link.MaxDownloads {
		link.IsActive = false
	}

	return s.linkRepo.Update(link)
}

// GetArtifactLinks retrieves all links for an artifact
func (s *ShareableLinkService) GetArtifactLinks(artifactID string, userID string) ([]*models.ShareableLink, error) {
	// Verify user has permission to see artifact links
	artifact, err := s.artifactRepo.GetByID(artifactID)
	if err != nil {
		return nil, fmt.Errorf("artifact not found: %w", err)
	}

	if artifact.CreatorID != userID {
		return nil, fmt.Errorf("only creator can view artifact links")
	}

	return s.linkRepo.GetByArtifact(artifactID)
}

// GetUserLinks retrieves all links created by a user
func (s *ShareableLinkService) GetUserLinks(userID string) ([]*models.ShareableLink, error) {
	return s.linkRepo.GetByCreator(userID)
}

// RevokeLink deactivates a link
func (s *ShareableLinkService) RevokeLink(linkID string, userID string) error {
	link, err := s.linkRepo.GetByID(linkID)
	if err != nil {
		return err
	}

	// Only creator can revoke
	if link.CreatedBy != userID {
		return fmt.Errorf("only creator can revoke this link")
	}

	link.IsActive = false
	return s.linkRepo.Update(link)
}

// ReactivateLink re-enables a previously revoked link
func (s *ShareableLinkService) ReactivateLink(linkID string, userID string) error {
	link, err := s.linkRepo.GetByID(linkID)
	if err != nil {
		return err
	}

	// Only creator can reactivate
	if link.CreatedBy != userID {
		return fmt.Errorf("only creator can reactivate this link")
	}

	// Check if link has expired
	if link.IsExpired() {
		return fmt.Errorf("cannot reactivate expired link")
	}

	// Check if max downloads already reached
	if link.IsMaxDownloadsReached() {
		return fmt.Errorf("cannot reactivate link: maximum downloads already reached")
	}

	link.IsActive = true
	return s.linkRepo.Update(link)
}

// DeleteLink permanently deletes a link
func (s *ShareableLinkService) DeleteLink(linkID string, userID string) error {
	link, err := s.linkRepo.GetByID(linkID)
	if err != nil {
		return err
	}

	// Only creator can delete
	if link.CreatedBy != userID {
		return fmt.Errorf("only creator can delete this link")
	}

	return s.linkRepo.Delete(linkID)
}

// GetFileInfo retrieves the file information for a shareable link
func (s *ShareableLinkService) GetFileInfo(token string) (*models.Artifact, *models.Amendment, string, error) {
	link, err := s.GetLinkByToken(token)
	if err != nil {
		return nil, nil, "", err
	}

	artifact, err := s.artifactRepo.GetByID(link.ArtifactID)
	if err != nil {
		return nil, nil, "", fmt.Errorf("artifact not found: %w", err)
	}

	// If amendment ID is specified, return amendment file
	if link.AmendmentID != "" {
		amendment, err := s.amendmentRepo.GetByID(link.AmendmentID)
		if err != nil {
			return nil, nil, "", fmt.Errorf("amendment not found: %w", err)
		}
		fileName := fmt.Sprintf("%s_amendment_%s", artifact.Name, amendment.ID[:8])
		return artifact, amendment, fileName, nil
	}

	// Return artifact file
	fileName := artifact.Name
	return artifact, nil, fileName, nil
}
