package services

import (
	"fmt"

	"github.com/madhu72/artifactsmanager/internal/blockchain"
	"github.com/madhu72/artifactsmanager/internal/db/models"
	"github.com/madhu72/artifactsmanager/internal/db/repositories"
)

type BlockchainService struct {
	blockchainRepo *repositories.BlockchainRepository
	difficulty     int
}

func NewBlockchainService(blockchainRepo *repositories.BlockchainRepository, difficulty int) *BlockchainService {
	return &BlockchainService{
		blockchainRepo: blockchainRepo,
		difficulty:     difficulty,
	}
}

// CreateBlockchain initializes a new blockchain for an artifact
func (s *BlockchainService) CreateBlockchain(artifactID, creatorID, documentHash string, metadata map[string]interface{}) (*models.Blockchain, error) {
	// Check if blockchain already exists
	existingChain, err := s.blockchainRepo.GetBlockchain(artifactID)
	if err == nil && existingChain != nil {
		return nil, fmt.Errorf("blockchain already exists for artifact %s", artifactID)
	}

	// Create new blockchain with genesis block
	chain := blockchain.NewBlockchain(artifactID, creatorID, documentHash, metadata, s.difficulty)

	// Save to repository
	if err := s.blockchainRepo.SaveBlockchain(chain); err != nil {
		return nil, fmt.Errorf("failed to save blockchain: %w", err)
	}

	return chain, nil
}

// GetBlockchain retrieves a blockchain by artifact ID
func (s *BlockchainService) GetBlockchain(artifactID string) (*models.Blockchain, error) {
	chain, err := s.blockchainRepo.GetBlockchain(artifactID)
	if err != nil {
		return nil, fmt.Errorf("failed to get blockchain: %w", err)
	}
	return chain, nil
}

// AddBlock adds a new block to an existing blockchain
func (s *BlockchainService) AddBlock(artifactID, action, actorID, documentHash, approvalHash string, metadata map[string]interface{}) (*models.Block, error) {
	// Get existing blockchain
	chain, err := s.blockchainRepo.GetBlockchain(artifactID)
	if err != nil {
		return nil, fmt.Errorf("blockchain not found: %w", err)
	}

	// Add block to chain
	block, err := blockchain.AddBlock(chain, action, actorID, documentHash, approvalHash, metadata)
	if err != nil {
		return nil, fmt.Errorf("failed to add block: %w", err)
	}

	// Save updated blockchain
	if err := s.blockchainRepo.SaveBlockchain(chain); err != nil {
		return nil, fmt.Errorf("failed to save blockchain: %w", err)
	}

	return block, nil
}

// ValidateChain validates the integrity of a blockchain
func (s *BlockchainService) ValidateChain(artifactID string) (*models.BlockValidationResult, error) {
	chain, err := s.blockchainRepo.GetBlockchain(artifactID)
	if err != nil {
		return nil, fmt.Errorf("blockchain not found: %w", err)
	}

	validation := blockchain.VerifyChainIntegrity(chain)
	return validation, nil
}

// GetBlock retrieves a specific block by index
func (s *BlockchainService) GetBlock(artifactID string, index int64) (*models.Block, error) {
	chain, err := s.blockchainRepo.GetBlockchain(artifactID)
	if err != nil {
		return nil, fmt.Errorf("blockchain not found: %w", err)
	}

	block, err := blockchain.GetBlockByIndex(chain, index)
	if err != nil {
		return nil, err
	}

	return block, nil
}

// GetBlockByVersion retrieves a block by version number
func (s *BlockchainService) GetBlockByVersion(artifactID string, version int) (*models.Block, error) {
	chain, err := s.blockchainRepo.GetBlockchain(artifactID)
	if err != nil {
		return nil, fmt.Errorf("blockchain not found: %w", err)
	}

	block, err := blockchain.GetBlockByVersion(chain, version)
	if err != nil {
		return nil, err
	}

	return block, nil
}

// GetVersionHistory retrieves all version blocks
func (s *BlockchainService) GetVersionHistory(artifactID string) ([]*models.Block, error) {
	chain, err := s.blockchainRepo.GetBlockchain(artifactID)
	if err != nil {
		return nil, fmt.Errorf("blockchain not found: %w", err)
	}

	return blockchain.GetVersionHistory(chain), nil
}

// GetChainStats returns statistics about a blockchain
func (s *BlockchainService) GetChainStats(artifactID string) (map[string]interface{}, error) {
	chain, err := s.blockchainRepo.GetBlockchain(artifactID)
	if err != nil {
		return nil, fmt.Errorf("blockchain not found: %w", err)
	}

	return blockchain.GetChainStats(chain), nil
}

// VerifyDocumentIntegrity verifies a document hash against blockchain
func (s *BlockchainService) VerifyDocumentIntegrity(artifactID string, version int, documentHash string) (*models.BlockValidationResult, error) {
	chain, err := s.blockchainRepo.GetBlockchain(artifactID)
	if err != nil {
		return nil, fmt.Errorf("blockchain not found: %w", err)
	}

	validation := blockchain.VerifyDocumentIntegrity(chain, version, documentHash)
	return validation, nil
}

// DetectTampering checks for tampering in the blockchain
func (s *BlockchainService) DetectTampering(artifactID string) ([]string, error) {
	chain, err := s.blockchainRepo.GetBlockchain(artifactID)
	if err != nil {
		return nil, fmt.Errorf("blockchain not found: %w", err)
	}

	issues := blockchain.DetectTampering(chain)
	return issues, nil
}

// GetChainDiagnostics returns comprehensive diagnostic information
func (s *BlockchainService) GetChainDiagnostics(artifactID string) (map[string]interface{}, error) {
	chain, err := s.blockchainRepo.GetBlockchain(artifactID)
	if err != nil {
		return nil, fmt.Errorf("blockchain not found: %w", err)
	}

	diagnostics := blockchain.GetChainDiagnostics(chain)
	return diagnostics, nil
}

// GetLatestBlock returns the most recent block
func (s *BlockchainService) GetLatestBlock(artifactID string) (*models.Block, error) {
	chain, err := s.blockchainRepo.GetBlockchain(artifactID)
	if err != nil {
		return nil, fmt.Errorf("blockchain not found: %w", err)
	}

	block := blockchain.GetLatestBlock(chain)
	if block == nil {
		return nil, fmt.Errorf("no blocks in blockchain")
	}

	return block, nil
}

// AddPendingBlock adds a block to pending (for amendments)
func (s *BlockchainService) AddPendingBlock(artifactID string, action, actorID, documentHash string, metadata map[string]interface{}) error {
	chain, err := s.blockchainRepo.GetBlockchain(artifactID)
	if err != nil {
		return fmt.Errorf("blockchain not found: %w", err)
	}

	prevBlock := blockchain.GetLatestBlock(chain)
	if prevBlock == nil {
		return fmt.Errorf("no blocks in blockchain")
	}

	// Create pending block
	pendingBlock := blockchain.CreateBlock(prevBlock, action, actorID, documentHash, "", metadata)
	blockchain.AddPendingBlock(chain, pendingBlock)

	// Save updated blockchain
	if err := s.blockchainRepo.SaveBlockchain(chain); err != nil {
		return fmt.Errorf("failed to save blockchain: %w", err)
	}

	return nil
}

// ApprovePendingBlock moves a pending block to the main chain
func (s *BlockchainService) ApprovePendingBlock(artifactID string, pendingIndex int, approvalHash string) (*models.Block, error) {
	chain, err := s.blockchainRepo.GetBlockchain(artifactID)
	if err != nil {
		return nil, fmt.Errorf("blockchain not found: %w", err)
	}

	if pendingIndex < 0 || pendingIndex >= len(chain.PendingBlocks) {
		return nil, fmt.Errorf("invalid pending block index")
	}

	// Set approval hash
	chain.PendingBlocks[pendingIndex].ApprovalHash = approvalHash

	// Approve and add to chain
	block, err := blockchain.ApprovePendingBlock(chain, pendingIndex)
	if err != nil {
		return nil, fmt.Errorf("failed to approve pending block: %w", err)
	}

	// Save updated blockchain
	if err := s.blockchainRepo.SaveBlockchain(chain); err != nil {
		return nil, fmt.Errorf("failed to save blockchain: %w", err)
	}

	return block, nil
}

// RejectPendingBlock removes a pending block
func (s *BlockchainService) RejectPendingBlock(artifactID string, pendingIndex int) error {
	chain, err := s.blockchainRepo.GetBlockchain(artifactID)
	if err != nil {
		return fmt.Errorf("blockchain not found: %w", err)
	}

	if err := blockchain.RemovePendingBlock(chain, pendingIndex); err != nil {
		return fmt.Errorf("failed to remove pending block: %w", err)
	}

	// Save updated blockchain
	if err := s.blockchainRepo.SaveBlockchain(chain); err != nil {
		return fmt.Errorf("failed to save blockchain: %w", err)
	}

	return nil
}

// GetPendingBlocks returns all pending blocks for an artifact
func (s *BlockchainService) GetPendingBlocks(artifactID string) ([]*models.Block, error) {
	chain, err := s.blockchainRepo.GetBlockchain(artifactID)
	if err != nil {
		return nil, fmt.Errorf("blockchain not found: %w", err)
	}

	return chain.PendingBlocks, nil
}
