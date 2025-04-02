package embeddinggenerator

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"projectKnowledge/internal/confluence"
	"projectKnowledge/internal/models"
	"projectKnowledge/pkg/utils"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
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
	Title    string         `json:"title"`
	Content  string         `json:"content"`
	Metadata map[string]any `json:"metadata"`
}

type EmbeddingGenerator struct {
	bedrockClient    *bedrockruntime.Client
	openSearchClient *opensearch.Client
}

func NewEmbeddingGenerator(cfg aws.Config, opensearchDomain string) (*EmbeddingGenerator, error) {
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
	return &EmbeddingGenerator{
		bedrockClient:    bedrockruntime.NewFromConfig(cfg),
		openSearchClient: osClient,
	}, nil
}

func (eg *EmbeddingGenerator) ProcessConfluenceUpdate(ctx context.Context, data string) (string, error) {
	log.Printf("Processing confluence update: %s", data)
	var du models.DataUpdate
	err := json.Unmarshal([]byte(data), &du)
	if err != nil {
		log.Printf("Failed to unmarshal data update: %s", err.Error())
		return "", err
	}
	log.Printf("Decomposed data: %v", du)
	decompressed, err := utils.DecompressMessage(du.Body)
	if err != nil {
		log.Printf("Failed to decompress message: %s", err.Error())
		return "", err
	}
	log.Printf("Decompressed page: %s", string(decompressed))
	embedding, err := eg.generateEmbedding(ctx, decompressed)
	if err != nil {
		return "", fmt.Errorf("generate new embedding: %w", err)
	}
	log.Printf("Generated embedding: %v", embedding)

	// Parse the decompressed data to get metadata
	// TODO: This is a temporary solution to get the metadata
	// TODO: We need to get the metadata from the source based on the type of the content
	var confluencePage confluence.ConfluencePage
	if err := json.Unmarshal([]byte(decompressed), &confluencePage); err != nil {
		return "", fmt.Errorf("failed to unmarshal content message: %w", err)
	}
	metadata := map[string]any{
		"author": confluencePage.AuthorID,
	}

	// Store the embedding in OpenSearch
	id, err := eg.storeEmbedding(ctx, string(decompressed), embedding, metadata)
	if err != nil {
		return "", fmt.Errorf("store embedding: %w", err)
	}
	log.Printf("Stored embedding in OpenSearch with id %s", id)

	return id, nil
}

func (eg *EmbeddingGenerator) storeEmbedding(ctx context.Context, content string, vector []float32, metadata map[string]any) (string, error) {
	document := models.OpenSearchEntry{
		Content:   content,
		Vector:    vector,
		Metadata:  metadata,
		Timestamp: time.Now(),
	}

	documentJSON, err := json.Marshal(document)
	if err != nil {
		return "", fmt.Errorf("failed to marshal document: %w", err)
	}

	indexReq := &opensearchapi.IndexRequest{
		Index: "knowledge_base",
		Body:  bytes.NewReader(documentJSON),
	}

	resp, err := indexReq.Do(ctx, eg.openSearchClient)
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

func (kb *EmbeddingGenerator) generateEmbedding(ctx context.Context, text []byte) ([]float32, error) {
	requestBody := struct {
		InputText string `json:"inputText"`
	}{
		InputText: string(text),
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request body: %w", err)
	}

	input := &bedrockruntime.InvokeModelInput{
		ModelId: aws.String("amazon.titan-embed-text-v1"),
		Body:    jsonBody,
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
