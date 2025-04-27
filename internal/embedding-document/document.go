package embeddingdocument

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"projectKnowledge/internal/models"

	"github.com/aws/aws-sdk-go-v2/aws"
	opensearch "github.com/opensearch-project/opensearch-go/v2"
	opensearchapi "github.com/opensearch-project/opensearch-go/v2/opensearchapi"
	requestsigner "github.com/opensearch-project/opensearch-go/v2/signer/awsv2"
)

type EmbeddingDocument struct {
	Client *opensearch.Client
}

func NewOpenSearch(cfg aws.Config, opensearchDomain string) (*EmbeddingDocument, error) {
	signer, err := requestsigner.NewSignerWithService(cfg, "es")
	if err != nil {
		return nil, fmt.Errorf("failed to create signer: %w", err)
	}
	osClient, err := opensearch.NewClient(opensearch.Config{
		Addresses: []string{opensearchDomain},
		Signer:    signer,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create OpenSearch client: %w", err)
	}
	return &EmbeddingDocument{Client: osClient}, nil
}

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
