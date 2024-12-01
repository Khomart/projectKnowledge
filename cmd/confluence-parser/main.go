package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"projectKnowledge/internal/confluence"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

func handler(ctx context.Context) error {
	fmt.Println("Started")
	atlassianDomain := os.Getenv("ATLASSIAN_DOMAIN")
	if atlassianDomain == "" {
		return fmt.Errorf("ATLASSIAN_DOMAIN environment variable is not set")
	}
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return fmt.Errorf("unable to load SDK config: %w", err)
	}
	confluenceClient, err := confluence.NewClient(ctx, atlassianDomain, cfg)
	if err != nil {
		return err
	}
	now := time.Now()
	results, err := confluenceClient.Search(ctx, now.Add(-8*time.Hour), now)
	if err != nil {
		return err
	}
	pages := []confluence.ConfluencePage{}
	if results.Size == 0 {
		fmt.Println("No results found.")
		return nil
	}

	fmt.Println("Results:")
	for _, result := range results.Results {
		fmt.Printf("getting page id %s\n", result.ID)
		page, err := confluenceClient.GetPage(ctx, result.ID)
		if err != nil {
			return err
		}
		pages = append(pages, *page)
		fmt.Printf("Title: %s\n", result.Title)
		fmt.Println("---")
	}
	// Initialize SQS client
	sqsClient := sqs.NewFromConfig(cfg)
	queueURL := os.Getenv("SQS_QUEUE_URL")
	if queueURL == "" {
		return fmt.Errorf("SQS_QUEUE_URL environment variable is not set")
	}

	// Convert page to JSON
	pagesJSON, err := json.Marshal(pages)
	if err != nil {
		return fmt.Errorf("failed to marshal page: %w", err)
	}

	// Send message to SQS
	_, err = sqsClient.SendMessage(ctx, &sqs.SendMessageInput{
		QueueUrl:    aws.String(queueURL),
		MessageBody: aws.String(string(pagesJSON)),
	})
	if err != nil {
		return fmt.Errorf("failed to send message to SQS: %w", err)
	}
	// Changed page titles:
	titles := ""
	for i, p := range pages {
		if i > 0 {
			titles = titles + ", "
		}
		titles = titles + p.Title
	}
	fmt.Printf("Sent pages '%s' to SQS\n", titles)

	return nil
}

func main() {
	lambda.Start(handler)
}
