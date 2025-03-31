package embeddingprocessing

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"projectKnowledge/internal/models"
	"projectKnowledge/pkg/utils"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	opensearch "github.com/opensearch-project/opensearch-go/v2"
	opensearchapi "github.com/opensearch-project/opensearch-go/v2/opensearchapi"
	requestsigner "github.com/opensearch-project/opensearch-go/v2/signer/awsv2"
)

type DocumentVector struct {
	ID       string      `json:"_id"`
	Content  string      `json:"content"`
	Score    float32     `json:"_score"`
	Metadata interface{} `json:"metadata"`
}

type EmbeddingProcessor struct {
	bedrockClient    *bedrockruntime.Client
	openSearchClient *opensearch.Client
}

func NewEmbeddingProcessor(cfg aws.Config, opensearchDomain string) (*EmbeddingProcessor, error) {
	signer, err := requestsigner.NewSignerWithService(cfg, "es")
	if err != nil {
		return nil, err
	}
	osClient, err := opensearch.NewClient(opensearch.Config{
		Addresses: []string{opensearchDomain},
		Signer:    signer,
	})
	if err != nil {
		return nil, err
	}
	return &EmbeddingProcessor{
		bedrockClient:    bedrockruntime.NewFromConfig(cfg),
		openSearchClient: osClient,
	}, nil
}

func (ep *EmbeddingProcessor) ProcessConfluenceUpdate(ctx context.Context, data string, dataType models.SourceType) error {
	decompressed, err := utils.DecompressMessage(data)
	if err != nil {
		return fmt.Errorf("failed to decompress message: %w", err)
	}

	embedding, err := ep.generateEmbedding(ctx, decompressed)
	if err != nil {
		return fmt.Errorf("generate embedding: %w", err)
	}

	// Find related documents
	relatedDocs, err := ep.findSimilarDocuments(ctx, embedding, 0.7)
	if err != nil {
		return fmt.Errorf("find related documents: %w", err)
	}

	// TODO: Process relatedDocs as needed
	_ = relatedDocs // Temporary to avoid unused variable error

	return nil
}

func (ep *EmbeddingProcessor) generateEmbedding(ctx context.Context, text []byte) ([]float32, error) {
	input := &bedrockruntime.InvokeModelInput{
		ModelId: aws.String("amazon.titan-embed-text-v1"),
		Body:    []byte(fmt.Sprintf(`{"inputText": "%s"}`, text)),
	}

	resp, err := ep.bedrockClient.InvokeModel(ctx, input)
	if err != nil {
		return nil, err
	}

	var result struct {
		Embedding []float32 `json:"embedding"`
	}
	err = json.Unmarshal(resp.Body, &result)
	return result.Embedding, err
}

func (ep *EmbeddingProcessor) findSimilarDocuments(ctx context.Context, vector []float32, threshold float32) ([]DocumentVector, error) {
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
		return nil, fmt.Errorf("failed to marshal query: %w", err)
	}

	searchReq := &opensearchapi.SearchRequest{
		Index: []string{"knowledge_base"},
		Body:  bytes.NewReader(queryJSON),
	}

	resp, err := searchReq.Do(ctx, ep.openSearchClient)
	if err != nil {
		return nil, fmt.Errorf("failed to execute search: %w", err)
	}
	defer resp.Body.Close()

	var results []DocumentVector

	var searchResults struct {
		Hits struct {
			Hits []struct {
				ID     string                 `json:"_id"`
				Score  float32                `json:"_score"`
				Source map[string]interface{} `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&searchResults); err != nil {
		return nil, fmt.Errorf("failed to decode search response: %w", err)
	}

	for _, hit := range searchResults.Hits.Hits {
		if hit.Score >= threshold {
			doc := DocumentVector{
				ID:    hit.ID,
				Score: hit.Score,
			}

			if content, ok := hit.Source["content"].(string); ok {
				doc.Content = content
			}
			if metadata, ok := hit.Source["metadata"]; ok {
				doc.Metadata = metadata
			}

			results = append(results, doc)
		}
	}

	return results, nil
}
