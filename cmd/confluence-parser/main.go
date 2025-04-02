package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"projectKnowledge/internal/awsimplementation"
	"projectKnowledge/internal/confluence"
	"projectKnowledge/internal/models"
	"projectKnowledge/pkg/utils"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/gofrs/uuid"
)

var confluenceClient *confluence.Client
var sqsClient *awsimplementation.SQSClient

func init() {
	// Set log flags to include file and line information
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	ctx := context.Background()
	atlassianDomain := os.Getenv("ATLASSIAN_DOMAIN")
	if atlassianDomain == "" {
		panic(fmt.Errorf("ATLASSIAN_DOMAIN environment variable is not set"))
	}
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		panic(fmt.Errorf("unable to load SDK config: %w", err))
	}
	secretName := os.Getenv("SECRET_NAME")
	if atlassianDomain == "" {
		panic(fmt.Errorf("SECRET_NAME environment variable is not set"))
	}
	cc, err := confluence.NewClient(ctx, atlassianDomain, cfg, secretName)
	if err != nil {
		panic(err)
	}
	confluenceClient = cc
	queueURL := os.Getenv("SQS_QUEUE_URL")
	if queueURL == "" {
		panic(fmt.Errorf("SQS_QUEUE_URL environment variable is not set"))
	}
	sqsClient = awsimplementation.NewSQSClient(cfg, queueURL)
}

func handler(ctx context.Context) error {
	log.Println("Started")
	now := time.Now()
	results, err := confluenceClient.Search(ctx, now.Add(-8*time.Hour), now)
	if err != nil {
		return err
	}
	if results.Size == 0 {
		log.Println("No results found.")
		return nil
	}

	log.Println("Results:")
	for _, result := range results.Results {
		log.Printf("Getting page ID: %s", result.ID)
		page, err := confluenceClient.GetPage(ctx, result.ID)
		if err != nil {
			return err
		}
		compressed, err := utils.CompressMessage(page)
		if err != nil {
			return err
		}
		uuid, err := uuid.NewV4()
		if err != nil {
			return err
		}
		dataUpdate := models.DataUpdate{
			Type: models.SourceTypeConfluence,
			Body: compressed,
			ID:   uuid.String(),
		}
		serialized, err := json.Marshal(dataUpdate)
		if err != nil {
			return err
		}
		log.Printf("Serialized data: %s", serialized)

		// Send message to SQS
		err = sqsClient.SendMessage(ctx, string(serialized))
		if err != nil {
			return fmt.Errorf("failed to send message to SQS: %w", err)
		}

		log.Printf("Sent page '%s' to SQS", result.Title)
		log.Printf("Title: %s", result.Title)
		log.Println("---")
	}

	return nil
}

func main() {
	lambda.Start(handler)
}
