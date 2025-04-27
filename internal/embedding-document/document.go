package embeddingdocument

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"projectKnowledge/internal/models"

	opensearchapi "github.com/opensearch-project/opensearch-go/v2/opensearchapi"
)

// Package embeddingdocument provides an abstraction for working with OpenSearch documents
// for embedding and retrieval operations.

// OpenSearchClient abstracts the OpenSearch index operation for testability.
// It is implemented by the real OpenSearch client and can be mocked in tests.
type OpenSearchClient interface {
	// Do executes an OpenSearch API request and returns the response.
	Do(ctx context.Context, req opensearchapi.Request) (*opensearchapi.Response, error)
	// Perform executes a raw HTTP request against OpenSearch.
	Perform(*http.Request) (*http.Response, error)
}

// EmbeddingDocument provides methods to interact with OpenSearch for document storage and retrieval.
type EmbeddingDocument struct {
	Client OpenSearchClient
}

// NewEmbeddingDocument constructs an EmbeddingDocument with an injected OpenSearch client.
func NewEmbeddingDocument(osClient OpenSearchClient) *EmbeddingDocument {
	return &EmbeddingDocument{Client: osClient}
}

// GetDocument retrieves a document by ID from OpenSearch.
func (ed *EmbeddingDocument) GetDocument(ctx context.Context, id string) (*models.Document, error) {
	getReq := &opensearchapi.GetRequest{
		Index:      "knowledge_base",
		DocumentID: id,
	}
	resp, err := getReq.Do(ctx, ed.Client)
	if err != nil {
		return nil, fmt.Errorf("failed to get document from OpenSearch: %w", err)
	}
	defer resp.Body.Close()

	var document models.Document
	if err := json.NewDecoder(resp.Body).Decode(&document); err != nil {
		return nil, fmt.Errorf("failed to decode document response: %w", err)
	}
	return &document, nil
}

// UpdateDocument updates a document in OpenSearch with the given update body.
func (ed *EmbeddingDocument) UpdateDocument(ctx context.Context, id string, updateBody map[string]interface{}) error {

	// Marshal the update body to JSON
	updateJSON, err := json.Marshal(updateBody)
	if err != nil {
		return fmt.Errorf("failed to marshal update body: %w", err)
	}

	// Create and execute the update request
	updateReq := &opensearchapi.UpdateRequest{
		Index:      "knowledge_base",
		DocumentID: id,
		Body:       bytes.NewReader(updateJSON),
	}

	resp, err := updateReq.Do(ctx, ed.Client)
	if err != nil {
		return fmt.Errorf("failed to update document in OpenSearch: %w", err)
	}
	defer resp.Body.Close()

	return nil
}

// SearchSimilar finds documents in OpenSearch similar to the given vector and above the threshold.
func (ed *EmbeddingDocument) SearchSimilar(ctx context.Context, vector []float32, threshold float32) ([]models.DocumentVector, error) {
	log.Printf("Starting findSimilarDocuments with vector length: %d and threshold: %f", len(vector), threshold)

	query := map[string]interface{}{
		"size": 10,
		"query": map[string]interface{}{
			"knn": map[string]interface{}{
				"vector": map[string]interface{}{
					"vector": vector,
					"k":      10,
				},
			},
		},
	}

	queryJSON, err := json.Marshal(query)
	if err != nil {
		log.Printf("Error marshaling query: %v", err)
		return nil, fmt.Errorf("failed to marshal query: %w", err)
	}
	log.Printf("Generated query: %s", string(queryJSON))

	searchReq := &opensearchapi.SearchRequest{
		Index: []string{"knowledge_base"},
		Body:  bytes.NewReader(queryJSON),
	}

	log.Printf("Executing search request to OpenSearch")
	resp, err := searchReq.Do(ctx, ed.Client)
	if err != nil {
		log.Printf("Error executing search: %v", err)
		return nil, fmt.Errorf("failed to execute search: %w", err)
	}
	defer resp.Body.Close()

	var results []models.DocumentVector

	var searchResults struct {
		Hits struct {
			Total struct {
				Value int `json:"value"`
			} `json:"total"`
			Hits []struct {
				ID     string                 `json:"_id"`
				Score  float32                `json:"_score"`
				Source models.OpenSearchEntry `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}

	log.Printf("Decoding search response")

	// Read the response body into a buffer
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Error reading response body: %v", err)
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Log the raw response
	log.Printf("Raw response: %s", string(bodyBytes))

	// Create a new reader from the buffer for JSON decoding
	if err := json.NewDecoder(bytes.NewReader(bodyBytes)).Decode(&searchResults); err != nil {
		log.Printf("Error decoding search response: %v", err)
		return nil, fmt.Errorf("failed to decode search response: %w", err)
	}

	log.Printf("Found %d total hits", searchResults.Hits.Total.Value)
	log.Printf("Processing %d hits", len(searchResults.Hits.Hits))

	for i, hit := range searchResults.Hits.Hits {
		log.Printf("Processing hit %d: ID=%s, Score=%f", i+1, hit.ID, hit.Score)

		if hit.Score >= threshold {
			log.Printf("Hit %s meets threshold requirement (score: %f >= threshold: %f)", hit.ID, hit.Score, threshold)

			doc := models.DocumentVector{
				ID:    hit.ID,
				Score: hit.Score,
			}

			doc.Content = hit.Source.Content
			log.Printf("Found content for document %s (length: %d)", hit.ID, len(doc.Content))

			doc.Metadata = hit.Source.Metadata
			log.Printf("Found metadata for document %s", hit.ID)

			results = append(results, doc)
			log.Printf("Added document %s to results", hit.ID)
		} else {
			log.Printf("Hit %s below threshold (score: %f < threshold: %f)", hit.ID, hit.Score, threshold)
		}
	}

	log.Printf("Completed findSimilarDocuments. Found %d documents meeting threshold", len(results))
	return results, nil
}

func (ed *EmbeddingDocument) IndexDocument(ctx context.Context, document models.OpenSearchEntry) (string, error) {
	documentJSON, err := json.Marshal(document)
	if err != nil {
		return "", fmt.Errorf("failed to marshal document: %w", err)
	}
	indexReq := &opensearchapi.IndexRequest{
		Index: "knowledge_base",
		Body:  bytes.NewReader(documentJSON),
	}
	resp, err := indexReq.Do(ctx, ed.Client)
	if err != nil {
		return "", fmt.Errorf("failed to index document: %w", err)
	}
	defer resp.Body.Close()
	if resp.IsError() {
		var result map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return "", fmt.Errorf("failed to decode error response: %w", err)
		}
		return "", fmt.Errorf("OpenSearch error: %v", result)
	}
	var result struct {
		ID string `json:"_id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}
	return result.ID, nil
}
