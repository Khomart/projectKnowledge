package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"projectKnowledge/internal/awsimplementation"
	"projectKnowledge/internal/usecases/embeddinggenerator"

	"github.com/aws/aws-sdk-go-v2/config"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
)

var embeddingGenerator *embeddinggenerator.EmbeddingGenerator
var sqsClient *awsimplementation.SQSClient

func init() {
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		log.Printf("Failed to load config: %s", err.Error())
		panic(err)
	}
	queueURL := os.Getenv("SQS_QUEUE_URL")
	if queueURL == "" {
		log.Printf("SQS_QUEUE_URL is not set")
		panic(fmt.Errorf("SQS_QUEUE_URL is not set"))
	}
	opensearchDomain := os.Getenv("OPENSEARCH_DOMAIN")
	if opensearchDomain == "" {
		log.Printf("OPENSEARCH_DOMAIN is not set")
		panic(fmt.Errorf("OPENSEARCH_DOMAIN is not set"))
	}

	eg, err := embeddinggenerator.NewEmbeddingGenerator(cfg, queueURL, opensearchDomain)
	if err != nil {
		log.Printf("Failed to create knowledge builder: %s", err.Error())
		panic(err)
	}
	embeddingGenerator = eg
	sqsClient = awsimplementation.NewSQSClient(cfg, queueURL)
}

func handler(ctx context.Context, sqsEvent events.SQSEvent) error {
	log.Println("Start")
	log.Printf("found %d records updated", len(sqsEvent.Records))
	for _, record := range sqsEvent.Records {
		id, err := embeddingGenerator.ProcessConfluenceUpdate(ctx, record.Body)
		if err != nil {
			log.Printf("Failed to process confluence update: %s", err.Error())
			return err
		}
		log.Println("Processing create")
		sqsClient.SendMessage(ctx, id)
	}
	return nil
}
func main() {
	lambda.Start(handler)
}
