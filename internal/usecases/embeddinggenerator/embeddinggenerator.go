// Package embeddinggenerator provides the usecase logic for processing Confluence updates,
// generating embeddings, and managing OpenSearch and SQS interactions for the embedding generator Lambda.
package embeddinggenerator

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"projectKnowledge/internal/models"
	"projectKnowledge/pkg/utils"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	opensearchapi "github.com/opensearch-project/opensearch-go/v2/opensearchapi"
)

// SQSClient is an interface for sending messages to SQS (for testability).
type SQSClient interface {
	// SendMessage sends a message to SQS.
	SendMessage(ctx context.Context, message string) error
}

// BedrockClient abstracts the Bedrock model invocation for testability.
type BedrockClient interface {
	InvokeModel(ctx context.Context, params *bedrockruntime.InvokeModelInput, optFns ...func(*bedrockruntime.Options)) (*bedrockruntime.InvokeModelOutput, error)
}

// OpenSearchClient abstracts the OpenSearch index operation for testability.
type OpenSearchClient interface {
	Do(ctx context.Context, req opensearchapi.Request) (*opensearchapi.Response, error)
}

// EmbeddingGenerator handles the business logic for processing Confluence updates,
// generating embeddings, storing them in OpenSearch, and sending results to SQS.
type EmbeddingGenerator struct {
	bedrockClient    BedrockClient
	openSearchClient OpenSearchClient
	sqsClient        SQSClient
}

// NewEmbeddingGenerator constructs a new EmbeddingGenerator with all dependencies injected.
func NewEmbeddingGenerator(bedrockClient BedrockClient, openSearchClient OpenSearchClient, sqsClient SQSClient) *EmbeddingGenerator {
	return &EmbeddingGenerator{
		bedrockClient:    bedrockClient,
		openSearchClient: openSearchClient,
		sqsClient:        sqsClient,
	}
}

// HandleSQSEvent processes an SQS event, generates embeddings for each record, and sends results to SQS.
// It logs a summary and returns an aggregated error if any records fail.
func (eg *EmbeddingGenerator) HandleSQSEvent(ctx context.Context, sqsEvent events.SQSEvent) error {
	log.Println("Starting embedding generator")
	log.Printf("Found %d records updated", len(sqsEvent.Records))
	var errorMessages []string
	successCount := 0
	for i, record := range sqsEvent.Records {
		id, err := eg.processConfluenceUpdate(ctx, record.Body)
		if err != nil {
			errMsg := fmt.Sprintf("Record %d: Failed to process confluence update: %s", i, err.Error())
			log.Println(errMsg)
			errorMessages = append(errorMessages, errMsg)
			continue
		}
		log.Println("Processing create")
		ei := models.EmbeddingInsertion{DocumentID: id}
		serialized, err := json.Marshal(ei)
		if err != nil {
			errMsg := fmt.Sprintf("Record %d: Failed to marshal embedding insertion: %s", i, err.Error())
			log.Println(errMsg)
			errorMessages = append(errorMessages, errMsg)
			continue
		}
		if err := eg.sqsClient.SendMessage(ctx, string(serialized)); err != nil {
			errMsg := fmt.Sprintf("Record %d: Failed to send embedding insertion to SQS: %s", i, err.Error())
			log.Println(errMsg)
			errorMessages = append(errorMessages, errMsg)
			continue
		}
		successCount++
	}
	log.Printf("Embedding generator summary: %d succeeded, %d failed", successCount, len(errorMessages))
	if len(errorMessages) > 0 {
		return fmt.Errorf("errors occurred during SQS event processing:\n%s", joinWithNewlines(errorMessages))
	}
	return nil
}

// joinWithNewlines joins a slice of strings with newlines.
func joinWithNewlines(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	result := lines[0]
	for _, line := range lines[1:] {
		result += "\n" + line
	}
	return result
}

// processConfluenceUpdate processes a single Confluence update and returns the new document ID.
func (eg *EmbeddingGenerator) processConfluenceUpdate(ctx context.Context, data string) (string, error) {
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

	// Store the embedding in OpenSearch
	id, err := eg.storeEmbedding(ctx, string(decompressed), embedding, nil)
	if err != nil {
		return "", fmt.Errorf("store embedding: %w", err)
	}
	log.Printf("Stored embedding in OpenSearch with id %s", id)

	return id, nil
}

// storeEmbedding stores the embedding in OpenSearch and returns the new document ID.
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
	resp, err := eg.openSearchClient.Do(ctx, indexReq)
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

// generateEmbedding generates an embedding for the given text using Bedrock.
func (eg *EmbeddingGenerator) generateEmbedding(ctx context.Context, text []byte) ([]float32, error) {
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
	resp, err := eg.bedrockClient.InvokeModel(ctx, input)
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
