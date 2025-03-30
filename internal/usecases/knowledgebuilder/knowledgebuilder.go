package knowledgebuilder

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"projectKnowledge/internal/models"
	"projectKnowledge/pkg/utils"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	opensearch "github.com/opensearch-project/opensearch-go/v2"
	opensearchapi "github.com/opensearch-project/opensearch-go/v2/opensearchapi"
	requestsigner "github.com/opensearch-project/opensearch-go/v2/signer/awsv2"
)

// const (
// 	prompt =
// )

type Request struct {
	Prompt            string   `json:"prompt"`
	MaxTokensToSample int      `json:"max_tokens_to_sample"`
	Temperature       float64  `json:"temperature,omitempty"`
	TopP              float64  `json:"top_p,omitempty"`
	TopK              int      `json:"top_k,omitempty"`
	StopSequences     []string `json:"stop_sequences,omitempty"`
}

type ContentMessage struct {
	Source      string  `json:"source"`
	ContentType string  `json:"content_type"`
	ContentID   string  `json:"content_id"`
	Timestamp   string  `json:"timestamp"`
	Payload     Payload `json:"payload"`
}

type Payload struct {
	Title    string                 `json:"title"`
	Content  string                 `json:"content"`
	Metadata map[string]interface{} `json:"metadata"`
}

type KnowledgeBuilder struct {
	sqsClient        *sqs.Client
	bedrockClient    *bedrockruntime.Client
	queueURL         string
	openSearchClient *opensearch.Client
}
type DocumentVector struct {
	ID       string      `json:"_id"`
	Content  string      `json:"content"`
	Score    float32     `json:"_score"`
	Metadata interface{} `json:"metadata"` // Update the type to match your actual metadata structure
}

func NewKnowledgeBuilder(cfg aws.Config, opensearchDomain string) (*KnowledgeBuilder, error) {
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
	return &KnowledgeBuilder{
		sqsClient:        sqs.NewFromConfig(cfg),
		bedrockClient:    bedrockruntime.NewFromConfig(cfg),
		queueURL:         os.Getenv("SQS_QUEUE_URL"),
		openSearchClient: osClient,
	}, nil
}

func (kb *KnowledgeBuilder) ProcessConfluenceUpdate(ctx context.Context, data string, dataType models.SourceType) error {
	decompressed, err := utils.DecompressMessage(data)
	if err != nil {
		log.Printf("Failed to decompress message: %s", err.Error())
		return err
	}
	log.Printf("Decompressed page title: %s", decompressed)
	embedding, err := kb.generateEmbedding(ctx, decompressed)
	if err != nil {
		return fmt.Errorf("generate embedding: %w", err)
	}

	// Find related documents
	relatedDocs, err := kb.findSimilarDocuments(ctx, embedding, 0.7)
	if err != nil {
		return fmt.Errorf("find related documents: %w", err)
	}

	return nil
}

func (kb *KnowledgeBuilder) generateEmbedding(ctx context.Context, text []byte) ([]float32, error) {
	input := &bedrockruntime.InvokeModelInput{
		ModelId: aws.String("amazon.titan-embed-text-v1"),
		Body:    []byte(fmt.Sprintf(`{"inputText": "%s"}`, text)),
	}

	resp, err := kb.bedrockClient.InvokeModel(ctx, input)
	if err != nil {
		return nil, err
	}

	var result struct {
		Embedding []float32 `json:"embedding"`
	}
	err = json.Unmarshal(resp.Body, &result)
	return result.Embedding, err

}
func (kb *KnowledgeBuilder) findSimilarDocuments(ctx context.Context, vector []float32, threshold float32) ([]DocumentVector, error) {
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

	// Marshal the query to JSON
	queryJSON, err := json.Marshal(query)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal query: %w", err)
	}

	// Create the search input
	searchReq := &opensearchapi.SearchRequest{
		Index: []string{"knowledge_base"},
		Body:  bytes.NewReader(queryJSON),
	}

	// Execute the search request
	resp, err := searchReq.Do(ctx, kb.openSearchClient)
	if err != nil {
		return nil, fmt.Errorf("failed to execute search: %w", err)
	}
	defer resp.Body.Close()

	// Parse the response and filter by threshold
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

			// Extract content and metadata from the source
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

// OS index
// PUT knowledge_base
// {
//   "settings": {
//     "index": {
//       "number_of_shards": 1,
//       "number_of_replicas": 0
//     }
//   },
//   "mappings": {
//     "properties": {
//       "content": {
//         "type": "text"
//       },
//       "vector": {
//         "type": "knn_vector",
//         "dimension": 1536
//       },
//       "metadata": {
//         "type": "object"
//       }
//     }
//   }
// }
