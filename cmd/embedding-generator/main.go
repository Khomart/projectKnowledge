package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"projectKnowledge/internal/awsimplementation"
	"projectKnowledge/internal/models"
	"projectKnowledge/internal/usecases/embeddinggenerator"

	"github.com/aws/aws-sdk-go-v2/config"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
)

var embeddingGenerator *embeddinggenerator.EmbeddingGenerator
var sqsClient *awsimplementation.SQSClient

func init() {
	// Set log flags to include file and line information
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		log.Printf("Failed to load config: %s", err.Error())
		panic(err)
	}
	queueURL := os.Getenv("EMBEDDING_QUEUE_URL")
	if queueURL == "" {
		log.Printf("EMBEDDING_QUEUE_URL is not set")
		panic(fmt.Errorf("EMBEDDING_QUEUE_URL is not set"))
	}
	opensearchDomain := os.Getenv("OPENSEARCH_DOMAIN")
	if opensearchDomain == "" {
		log.Printf("OPENSEARCH_DOMAIN is not set")
		panic(fmt.Errorf("OPENSEARCH_DOMAIN is not set"))
	}

	eg, err := embeddinggenerator.NewEmbeddingGenerator(cfg, opensearchDomain)
	if err != nil {
		log.Printf("Failed to create knowledge builder: %s", err.Error())
		panic(err)
	}
	embeddingGenerator = eg
	sqsClient = awsimplementation.NewSQSClient(cfg, queueURL)
}

func handler(ctx context.Context, sqsEvent events.SQSEvent) error {
	log.Println("Starting embedding generator")
	log.Printf("Found %d records updated", len(sqsEvent.Records))
	for _, record := range sqsEvent.Records {
		id, err := embeddingGenerator.ProcessConfluenceUpdate(ctx, record.Body)
		if err != nil {
			log.Printf("Failed to process confluence update: %s", err.Error())
			return err
		}
		log.Println("Processing create")
		ei := models.EmbeddingInsertion{DocumentID: id}
		serialized, err := json.Marshal(ei)
		if err != nil {
			log.Printf("Failed to marshal embedding insertion: %s", err.Error())
			return err
		}
		sqsClient.SendMessage(ctx, string(serialized))
	}
	return nil
}

func main() {
	lambda.Start(handler)
}
