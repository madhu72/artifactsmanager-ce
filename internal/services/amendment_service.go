package services

import (
	"fmt"
	"mime/multipart"
	"time"

	"github.com/madhu72/artifactsmanager-core/models"
	"github.com/madhu72/artifactsmanager-ce/internal/db/repositories"
	"github.com/madhu72/artifactsmanager-ce/internal/storage"
	"github.com/madhu72/artifactsmanager-ce/pkg/utils"
)

type AmendmentService struct {
	amendmentRepo  *repositories.AmendmentRepository
	artifactRepo   *repositories.ArtifactRepository
	fileStorage    *storage.FileStorage
	blockchainSvc  *BlockchainService
	permissionSvc  *PermissionService
}

func NewAmendmentService(
	amendmentRepo *repositories.AmendmentRepository,
	artifactRepo *repositories.ArtifactRepository,
	fileStorage *storage.FileStorage,
	blockchainSvc *BlockchainService,
	permissionSvc *PermissionService,
) *AmendmentService {
	return &AmendmentService{
		amendmentRepo: amendmentRepo,
		artifactRepo:  artifactRepo,
		fileStorage:   fileStorage,
		blockchainSvc: blockchainSvc,
		permissionSvc: permissionSvc,
	}
}

// ProposeAmendment creates a new amendment proposal
func (s *AmendmentService) ProposeAmendment(artifactID, proposerID, title, description string, file *multipart.FileHeader) (*models.Amendment, error) {
	// Verify artifact exists
	artifact, err := s.artifactRepo.GetByID(artifactID)
	if err != nil {
		return nil, fmt.Errorf("artifact not found: %w", err)
	}

	// Check if proposer has PROPOSE_CHANGE permission
	hasPermission, err := s.permissionSvc.CheckPermission(artifactID, proposerID, "PROPOSE_CHANGE")
	if err != nil || !hasPermission {
		return nil, fmt.Errorf("user does not have permission to propose changes")
	}

	// Save proposed file
	nextVersion := artifact.CurrentVersion + 1
	storedFile, err := s.fileStorage.SaveFile(file, artifactID, nextVersion)
	if err != nil {
		return nil, fmt.Errorf("failed to save proposed file: %w", err)
	}

	// Create amendment
	amendment := &models.Amendment{
		ID:          utils.GenerateID(),
		ArtifactID:  artifactID,
		ProposerID:  proposerID,
		Title:       title,
		Description: description,
		FilePath:    storedFile.Path,
		FileHash:    storedFile.Hash,
		Status:      "PENDING",
		CreatedAt:   time.Now(),
	}

	if err := s.amendmentRepo.Create(amendment); err != nil {
		s.fileStorage.DeleteFile(storedFile.Path)
		return nil, fmt.Errorf("failed to create amendment: %w", err)
	}

	// Add to blockchain pending blocks
	metadata := map[string]interface{}{
		"title":       title,
		"description": description,
		"proposer_id": proposerID,
	}
	if err := s.blockchainSvc.AddPendingBlock(artifactID, models.ActionUpdate, proposerID, storedFile.Hash, metadata); err != nil {
		// Log error but don't fail the amendment
	}

	return amendment, nil
}

// ApproveAmendment approves an amendment and applies it
func (s *AmendmentService) ApproveAmendment(amendmentID, reviewerID string) error {
	// Get amendment
	amendment, err := s.amendmentRepo.GetByID(amendmentID)
	if err != nil {
		return fmt.Errorf("amendment not found: %w", err)
	}

	// Get artifact
	artifact, err := s.artifactRepo.GetByID(amendment.ArtifactID)
	if err != nil {
		return fmt.Errorf("artifact not found: %w", err)
	}

	// Check if reviewer is the creator
	if artifact.CreatorID != reviewerID {
		return fmt.Errorf("only creator can approve amendments")
	}

	// Check if already processed
	if amendment.Status != "PENDING" {
		return fmt.Errorf("amendment is not pending")
	}

	// Calculate hash of proposed file to verify integrity
	proposedHash, err := s.fileStorage.CalculateFileHash(amendment.FilePath)
	if err != nil {
		return fmt.Errorf("failed to verify proposed file: %w", err)
	}

	if proposedHash != amendment.FileHash {
		return fmt.Errorf("proposed file has been tampered with")
	}

	// Update artifact
	artifact.CurrentVersion++
	artifact.CurrentHash = amendment.FileHash
	artifact.FilePath = amendment.FilePath
	artifact.UpdatedAt = time.Now()

	if err := s.artifactRepo.Update(artifact); err != nil {
		return fmt.Errorf("failed to update artifact: %w", err)
	}

	// Add block to blockchain
	blockMetadata := map[string]interface{}{
		"amendment_id":  amendmentID,
		"title":         amendment.Title,
		"proposer_id":   amendment.ProposerID,
		"approved_by":   reviewerID,
	}
	approvalHash := utils.GenerateID() // Simple approval hash
	_, err = s.blockchainSvc.AddBlock(amendment.ArtifactID, models.ActionUpdate, amendment.ProposerID, amendment.FileHash, approvalHash, blockMetadata)
	if err != nil {
		return fmt.Errorf("failed to add block to blockchain: %w", err)
	}

	// Update amendment status
	reviewedAt := time.Now()
	amendment.Status = "APPROVED"
	amendment.ReviewedAt = &reviewedAt
	amendment.ReviewedBy = reviewerID

	if err := s.amendmentRepo.Update(amendment); err != nil {
		return fmt.Errorf("failed to update amendment: %w", err)
	}

	return nil
}

// RejectAmendment rejects an amendment
func (s *AmendmentService) RejectAmendment(amendmentID, reviewerID string) error {
	// Get amendment
	amendment, err := s.amendmentRepo.GetByID(amendmentID)
	if err != nil {
		return fmt.Errorf("amendment not found: %w", err)
	}

	// Get artifact
	artifact, err := s.artifactRepo.GetByID(amendment.ArtifactID)
	if err != nil {
		return fmt.Errorf("artifact not found: %w", err)
	}

	// Check if reviewer is the creator
	if artifact.CreatorID != reviewerID {
		return fmt.Errorf("only creator can reject amendments")
	}

	// Check if already processed
	if amendment.Status != "PENDING" {
		return fmt.Errorf("amendment is not pending")
	}

	// Delete proposed file
	s.fileStorage.DeleteFile(amendment.FilePath)

	// Update amendment status
	reviewedAt := time.Now()
	amendment.Status = "REJECTED"
	amendment.ReviewedAt = &reviewedAt
	amendment.ReviewedBy = reviewerID

	if err := s.amendmentRepo.Update(amendment); err != nil {
		return fmt.Errorf("failed to update amendment: %w", err)
	}

	return nil
}

// GetAmendment retrieves an amendment by ID
func (s *AmendmentService) GetAmendment(amendmentID string) (*models.Amendment, error) {
	return s.amendmentRepo.GetByID(amendmentID)
}

// GetArtifactAmendments retrieves all amendments for an artifact
func (s *AmendmentService) GetArtifactAmendments(artifactID string) ([]*models.Amendment, error) {
	return s.amendmentRepo.GetByArtifact(artifactID)
}

// GetPendingAmendments retrieves pending amendments for an artifact
func (s *AmendmentService) GetPendingAmendments(artifactID string) ([]*models.Amendment, error) {
	return s.amendmentRepo.GetPendingByArtifact(artifactID)
}

// DeleteAmendment deletes an amendment (only by proposer if pending)
func (s *AmendmentService) DeleteAmendment(amendmentID, userID string) error {
	amendment, err := s.amendmentRepo.GetByID(amendmentID)
	if err != nil {
		return fmt.Errorf("amendment not found: %w", err)
	}

	// Only proposer can delete their own pending amendment
	if amendment.ProposerID != userID {
		return fmt.Errorf("only proposer can delete amendment")
	}

	if amendment.Status != "PENDING" {
		return fmt.Errorf("only pending amendments can be deleted")
	}

	// Delete proposed file
	s.fileStorage.DeleteFile(amendment.FilePath)

	// Delete amendment
	if err := s.amendmentRepo.Delete(amendmentID); err != nil {
		return fmt.Errorf("failed to delete amendment: %w", err)
	}

	return nil
}

// GetAmendmentFile retrieves the file path for an amendment
func (s *AmendmentService) GetAmendmentFile(amendmentID string) (*models.Amendment, string, string, error) {
	amendment, err := s.amendmentRepo.GetByID(amendmentID)
	if err != nil {
		return nil, "", "", fmt.Errorf("amendment not found: %w", err)
	}

	// Get artifact to get the filename
	artifact, err := s.artifactRepo.GetByID(amendment.ArtifactID)
	if err != nil {
		return nil, "", "", fmt.Errorf("artifact not found: %w", err)
	}

	// Generate filename for download (e.g., "document_v2_amendment.pdf")
	fileName := fmt.Sprintf("%s_v%d_amendment", artifact.Name, artifact.CurrentVersion+1)

	return amendment, amendment.FilePath, fileName, nil
}
