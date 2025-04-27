package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"projectKnowledge/internal/awsimplementation"
	embeddingdocument "projectKnowledge/internal/embedding-document"
	"projectKnowledge/internal/models"
	"projectKnowledge/internal/usecases/embeddingprocessing"
	"projectKnowledge/pkg/utils"

	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"

	"projectKnowledge/internal/clients/bedrock"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
)

var embeddingProcessor *embeddingprocessing.EmbeddingProcessor

func init() {
	// Set log flags to include file and line information
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	ctx := context.Background()
	// Load AWS configuration
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		panic(fmt.Errorf("unable to load SDK config: %w", err))
	}
	opensearchDomain := utils.MustGetenv("OPENSEARCH_DOMAIN")
	osWrapper, err := awsimplementation.NewOpenSearchClientWrapper(cfg, opensearchDomain)
	if err != nil {
		panic(fmt.Errorf("failed to initialize OpenSearch client: %w", err))
	}
	// Inject the OpenSearch client as an interface
	embeddingDocument := embeddingdocument.NewEmbeddingDocument(osWrapper)

	bedrockClient := bedrockruntime.NewFromConfig(cfg)
	bedrockWrapper := bedrock.New(bedrockClient)

	embeddingProcessor = embeddingprocessing.NewEmbeddingProcessor(bedrockWrapper, embeddingDocument)
}

func handleRequest(ctx context.Context, sqsEvent events.SQSEvent) error {
	// Process each message in the batch
	for _, message := range sqsEvent.Records {
		var ei models.EmbeddingInsertion
		if err := json.Unmarshal([]byte(message.Body), &ei); err != nil {
			log.Printf("Error unmarshaling message body, message.Body: %s, error: %v", message.Body, err)
			continue
		}

		// Process the document update
		if err := embeddingProcessor.ProcessUpdate(ctx, ei.DocumentID); err != nil {
			log.Printf("Error processing document %s: %v", ei.DocumentID, err)
			continue
		}

		log.Printf("Successfully processed document %s", ei.DocumentID)
	}

	return nil
}

func main() {
	lambda.Start(handleRequest)
}
