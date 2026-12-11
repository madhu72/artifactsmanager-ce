package services

import (
	"fmt"
	"strings"

	"github.com/blevesearch/bleve/v2"
	"github.com/blevesearch/bleve/v2/mapping"
	"github.com/blevesearch/bleve/v2/search"
	"github.com/blevesearch/bleve/v2/search/query"
	"github.com/madhu72/artifactsmanager-core/models"
)

// ArtifactDocument represents an artifact document for indexing
type ArtifactDocument struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Type        string   `json:"type"`
	CreatorID   string   `json:"creator_id"`
	Tags        []string `json:"tags"`
	MimeType    string   `json:"mime_type"`
	FileSize    int64    `json:"file_size"`
	CreatedAt   string   `json:"created_at"`
	UpdatedAt   string   `json:"updated_at"`
}

// SearchService handles full-text search operations
type SearchService struct {
	index bleve.Index
}

// NewSearchService creates a new search service
func NewSearchService(indexPath string) (*SearchService, error) {
	// Try to open existing index
	index, err := bleve.Open(indexPath)
	if err == bleve.ErrorIndexPathDoesNotExist {
		// Create new index with custom mapping
		mapping := buildIndexMapping()
		index, err = bleve.New(indexPath, mapping)
		if err != nil {
			return nil, fmt.Errorf("failed to create search index: %w", err)
		}
	} else if err != nil {
		return nil, fmt.Errorf("failed to open search index: %w", err)
	}

	return &SearchService{
		index: index,
	}, nil
}

// buildIndexMapping creates custom index mapping for artifacts
func buildIndexMapping() mapping.IndexMapping {
	// Create a custom mapping
	indexMapping := bleve.NewIndexMapping()

	// Create document mapping for artifacts
	artifactMapping := bleve.NewDocumentMapping()

	// Name field - analyzed with higher boost
	nameFieldMapping := bleve.NewTextFieldMapping()
	nameFieldMapping.Analyzer = "en"
	nameFieldMapping.Store = true
	nameFieldMapping.Index = true
	artifactMapping.AddFieldMappingsAt("name", nameFieldMapping)

	// Description field - analyzed
	descFieldMapping := bleve.NewTextFieldMapping()
	descFieldMapping.Analyzer = "en"
	descFieldMapping.Store = true
	descFieldMapping.Index = true
	artifactMapping.AddFieldMappingsAt("description", descFieldMapping)

	// Type field - keyword
	typeFieldMapping := bleve.NewKeywordFieldMapping()
	typeFieldMapping.Store = true
	typeFieldMapping.Index = true
	artifactMapping.AddFieldMappingsAt("type", typeFieldMapping)

	// CreatorID field - keyword
	creatorFieldMapping := bleve.NewKeywordFieldMapping()
	creatorFieldMapping.Store = true
	creatorFieldMapping.Index = true
	artifactMapping.AddFieldMappingsAt("creator_id", creatorFieldMapping)

	// Tags field - keyword array
	tagsFieldMapping := bleve.NewKeywordFieldMapping()
	tagsFieldMapping.Store = true
	tagsFieldMapping.Index = true
	artifactMapping.AddFieldMappingsAt("tags", tagsFieldMapping)

	// MimeType field - keyword
	mimeFieldMapping := bleve.NewKeywordFieldMapping()
	mimeFieldMapping.Store = true
	mimeFieldMapping.Index = true
	artifactMapping.AddFieldMappingsAt("mime_type", mimeFieldMapping)

	// FileSize field - numeric
	sizeFieldMapping := bleve.NewNumericFieldMapping()
	sizeFieldMapping.Store = true
	sizeFieldMapping.Index = true
	artifactMapping.AddFieldMappingsAt("file_size", sizeFieldMapping)

	// DateTime fields
	dateFieldMapping := bleve.NewDateTimeFieldMapping()
	dateFieldMapping.Store = true
	dateFieldMapping.Index = true
	artifactMapping.AddFieldMappingsAt("created_at", dateFieldMapping)
	artifactMapping.AddFieldMappingsAt("updated_at", dateFieldMapping)

	// Add document mapping
	indexMapping.AddDocumentMapping("artifact", artifactMapping)
	indexMapping.DefaultMapping = artifactMapping

	return indexMapping
}

// IndexArtifact adds or updates an artifact in the search index
func (s *SearchService) IndexArtifact(artifact *models.Artifact) error {
	doc := &ArtifactDocument{
		ID:          artifact.ID,
		Name:        artifact.Name,
		Description: artifact.Description,
		Type:        artifact.Type,
		CreatorID:   artifact.CreatorID,
		Tags:        artifact.Tags,
		MimeType:    artifact.MimeType,
		FileSize:    artifact.FileSize,
		CreatedAt:   artifact.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:   artifact.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	err := s.index.Index(artifact.ID, doc)
	if err != nil {
		return fmt.Errorf("failed to index artifact: %w", err)
	}

	return nil
}

// DeleteArtifact removes an artifact from the search index
func (s *SearchService) DeleteArtifact(artifactID string) error {
	err := s.index.Delete(artifactID)
	if err != nil {
		return fmt.Errorf("failed to delete artifact from index: %w", err)
	}
	return nil
}

// SearchRequest represents search parameters
type SearchRequest struct {
	Query     string   // Full-text search query
	CreatorID string   // Filter by creator
	Type      string   // Filter by artifact type
	Tags      []string // Filter by tags (any match)
	MimeType  string   // Filter by MIME type
	Limit     int      // Maximum results (default 50)
	Offset    int      // Pagination offset
	SortBy    string   // Sort field (relevance, created_at, updated_at, name)
	SortOrder string   // Sort order (asc, desc)
}

// SearchResult represents a search result
type SearchResult struct {
	ID          string              `json:"id"`
	Name        string              `json:"name"`
	Description string              `json:"description"`
	Type        string              `json:"type"`
	CreatorID   string              `json:"creator_id"`
	Tags        []string            `json:"tags"`
	MimeType    string              `json:"mime_type"`
	FileSize    int64               `json:"file_size"`
	Score       float64             `json:"score"`
	Highlights  map[string][]string `json:"highlights,omitempty"`
}

// SearchResponse represents search response with pagination
type SearchResponse struct {
	Results []*SearchResult `json:"results"`
	Total   uint64          `json:"total"`
	Limit   int             `json:"limit"`
	Offset  int             `json:"offset"`
}

// Search performs full-text search on artifacts
func (s *SearchService) Search(req *SearchRequest) (*SearchResponse, error) {
	// Build query
	query := s.buildQuery(req)

	// Create search request
	searchReq := bleve.NewSearchRequest(query)

	// Set limit and offset
	if req.Limit <= 0 {
		req.Limit = 50
	}
	if req.Limit > 100 {
		req.Limit = 100 // Max limit
	}
	searchReq.Size = req.Limit
	searchReq.From = req.Offset

	// Configure highlighting
	searchReq.Highlight = bleve.NewHighlightWithStyle("html")
	searchReq.Highlight.AddField("name")
	searchReq.Highlight.AddField("description")

	// Configure sorting
	if req.SortBy != "" && req.SortBy != "relevance" {
		desc := req.SortOrder == "desc"
		searchReq.SortBy([]string{req.SortBy})
		if desc {
			searchReq.SortByCustom(search.SortOrder{
				&search.SortField{
					Field: req.SortBy,
					Desc:  true,
				},
			})
		}
	}

	// Configure fields to return
	searchReq.Fields = []string{"*"}

	// Execute search
	searchResults, err := s.index.Search(searchReq)
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}

	// Build response
	response := &SearchResponse{
		Results: make([]*SearchResult, 0, len(searchResults.Hits)),
		Total:   searchResults.Total,
		Limit:   req.Limit,
		Offset:  req.Offset,
	}

	for _, hit := range searchResults.Hits {
		result := &SearchResult{
			ID:    hit.ID,
			Score: hit.Score,
		}

		// Extract fields
		if name, ok := hit.Fields["name"].(string); ok {
			result.Name = name
		}
		if desc, ok := hit.Fields["description"].(string); ok {
			result.Description = desc
		}
		if typ, ok := hit.Fields["type"].(string); ok {
			result.Type = typ
		}
		if creator, ok := hit.Fields["creator_id"].(string); ok {
			result.CreatorID = creator
		}
		if mime, ok := hit.Fields["mime_type"].(string); ok {
			result.MimeType = mime
		}
		if size, ok := hit.Fields["file_size"].(float64); ok {
			result.FileSize = int64(size)
		}

		// Extract tags (array)
		if tags, ok := hit.Fields["tags"].([]interface{}); ok {
			result.Tags = make([]string, 0, len(tags))
			for _, tag := range tags {
				if tagStr, ok := tag.(string); ok {
					result.Tags = append(result.Tags, tagStr)
				}
			}
		}

		// Extract highlights
		if len(hit.Fragments) > 0 {
			result.Highlights = hit.Fragments
		}

		response.Results = append(response.Results, result)
	}

	return response, nil
}

// buildQuery builds a Bleve query from search request
func (s *SearchService) buildQuery(req *SearchRequest) query.Query {
	queries := make([]query.Query, 0)

	// Full-text search on name and description
	if req.Query != "" {
		// Create match query for name (higher boost)
		nameQuery := bleve.NewMatchQuery(req.Query)
		nameQuery.SetField("name")
		nameQuery.SetBoost(2.0) // Name matches are more important

		// Create match query for description
		descQuery := bleve.NewMatchQuery(req.Query)
		descQuery.SetField("description")

		// Combine with OR (disjunction)
		textQuery := bleve.NewDisjunctionQuery(nameQuery, descQuery)
		queries = append(queries, textQuery)
	}

	// Filter by creator
	if req.CreatorID != "" {
		creatorQuery := bleve.NewTermQuery(req.CreatorID)
		creatorQuery.SetField("creator_id")
		queries = append(queries, creatorQuery)
	}

	// Filter by type
	if req.Type != "" {
		typeQuery := bleve.NewTermQuery(req.Type)
		typeQuery.SetField("type")
		queries = append(queries, typeQuery)
	}

	// Filter by MIME type
	if req.MimeType != "" {
		mimeQuery := bleve.NewTermQuery(req.MimeType)
		mimeQuery.SetField("mime_type")
		queries = append(queries, mimeQuery)
	}

	// Filter by tags (any match)
	if len(req.Tags) > 0 {
		tagQueries := make([]query.Query, 0, len(req.Tags))
		for _, tag := range req.Tags {
			tagQuery := bleve.NewTermQuery(tag)
			tagQuery.SetField("tags")
			tagQueries = append(tagQueries, tagQuery)
		}
		// Any tag matches (OR)
		tagsDisjunction := bleve.NewDisjunctionQuery(tagQueries...)
		queries = append(queries, tagsDisjunction)
	}

	// If no queries, return match all
	if len(queries) == 0 {
		return bleve.NewMatchAllQuery()
	}

	// If only one query, return it
	if len(queries) == 1 {
		return queries[0]
	}

	// Combine all queries with AND (conjunction)
	return bleve.NewConjunctionQuery(queries...)
}

// AutoComplete provides search suggestions
func (s *SearchService) AutoComplete(prefix, creatorID string, limit int) ([]string, error) {
	if prefix == "" || creatorID == "" {
		return []string{}, nil
	}

	// Create prefix query for name field
	query := bleve.NewPrefixQuery(strings.ToLower(prefix))
	query.SetField("name")

	creatorQuery := bleve.NewTermQuery(creatorID)
	creatorQuery.SetField("creator_id")
	searchReq := bleve.NewSearchRequest(bleve.NewConjunctionQuery(query, creatorQuery))
	searchReq.Size = limit
	searchReq.Fields = []string{"name"}

	results, err := s.index.Search(searchReq)
	if err != nil {
		return nil, fmt.Errorf("autocomplete failed: %w", err)
	}

	suggestions := make([]string, 0, len(results.Hits))
	seen := make(map[string]bool)

	for _, hit := range results.Hits {
		if name, ok := hit.Fields["name"].(string); ok {
			if !seen[name] {
				suggestions = append(suggestions, name)
				seen[name] = true
			}
		}
	}

	return suggestions, nil
}

// GetIndexStats returns statistics about the search index
func (s *SearchService) GetIndexStats(creatorID string) (map[string]interface{}, error) {
	if creatorID == "" {
		return nil, fmt.Errorf("creator ID is required")
	}
	query := bleve.NewTermQuery(creatorID)
	query.SetField("creator_id")
	request := bleve.NewSearchRequest(query)
	request.Size = 0
	result, err := s.index.Search(request)
	if err != nil {
		return nil, fmt.Errorf("failed to get document count: %w", err)
	}

	stats := map[string]interface{}{
		"document_count": result.Total,
	}

	return stats, nil
}

// Close closes the search index
func (s *SearchService) Close() error {
	return s.index.Close()
}

// ReindexAll reindexes all artifacts (useful for maintenance)
func (s *SearchService) ReindexAll(artifacts []*models.Artifact) error {
	batch := s.index.NewBatch()

	for _, artifact := range artifacts {
		doc := &ArtifactDocument{
			ID:          artifact.ID,
			Name:        artifact.Name,
			Description: artifact.Description,
			Type:        artifact.Type,
			CreatorID:   artifact.CreatorID,
			Tags:        artifact.Tags,
			MimeType:    artifact.MimeType,
			FileSize:    artifact.FileSize,
			CreatedAt:   artifact.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			UpdatedAt:   artifact.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}

		err := batch.Index(artifact.ID, doc)
		if err != nil {
			return fmt.Errorf("failed to add artifact to batch: %w", err)
		}

		// Commit batch every 100 documents
		if batch.Size() >= 100 {
			if err := s.index.Batch(batch); err != nil {
				return fmt.Errorf("failed to commit batch: %w", err)
			}
			batch = s.index.NewBatch()
		}
	}

	// Commit remaining documents
	if batch.Size() > 0 {
		if err := s.index.Batch(batch); err != nil {
			return fmt.Errorf("failed to commit final batch: %w", err)
		}
	}

	return nil
}
