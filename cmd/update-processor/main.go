package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"projectKnowledge/internal/usecases/embeddingprocessing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
)

var embeddingProcessor *embeddingprocessing.EmbeddingProcessor

type MessageBody struct {
	DocumentID string `json:"documentId"`
}

func init() {
	ctx := context.Background()
	// Load AWS configuration
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		panic(fmt.Errorf("unable to load SDK config: %w", err))
	}
	opensearchDomain := os.Getenv("OPENSEARCH_DOMAIN")
	if opensearchDomain == "" {
		panic(fmt.Errorf("OPENSEARCH_DOMAIN is not set"))
	}
	embeddingProcessor, err = embeddingprocessing.NewEmbeddingProcessor(cfg, opensearchDomain)
	if err != nil {
		panic(fmt.Errorf("failed to initialize embedding processor: %w", err))
	}
}

func handleRequest(ctx context.Context, sqsEvent events.SQSEvent) error {
	// Process each message in the batch
	for _, message := range sqsEvent.Records {
		var msgBody MessageBody
		if err := json.Unmarshal([]byte(message.Body), &msgBody); err != nil {
			log.Printf("Error unmarshaling message body: %v", err)
			continue
		}

		// Process the document update
		if err := embeddingProcessor.ProcessUpdate(ctx, msgBody.DocumentID); err != nil {
			log.Printf("Error processing document %s: %v", msgBody.DocumentID, err)
			continue
		}

		log.Printf("Successfully processed document %s", msgBody.DocumentID)
	}

	return nil
}

func main() {
	lambda.Start(handleRequest)
}
