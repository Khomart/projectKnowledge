package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"projectKnowledge/internal/awsimplementation"
	"projectKnowledge/internal/confluence"
	"projectKnowledge/pkg/utils"
	"strconv"
	"time"

	"projectKnowledge/internal/usecases/confluenceprocessing"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
)

// Time window for Confluence search (configurable)
var confluenceSearchWindow time.Duration
var confluenceClient *confluence.Client
var sqsClient *awsimplementation.SQSClient
var confluenceProcessor confluenceprocessing.ConfluenceProcessor

func init() {
	// Set log flags to include file and line information
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	ctx := context.Background()
	confluenceClient, sqsClient = initClients(ctx)
	confluenceProcessor = confluenceprocessing.NewConfluenceProcessor(confluenceClient, sqsClient)
}

// initClients initializes the Confluence and SQS clients.
func initClients(ctx context.Context) (*confluence.Client, *awsimplementation.SQSClient) {
	atlassianDomain := utils.MustGetenv("ATLASSIAN_DOMAIN")
	secretName := utils.MustGetenv("SECRET_NAME")
	queueURL := utils.MustGetenv("SQS_QUEUE_URL")
	confluenceSearchWindowHoursEnv := os.Getenv("CONFLUENCE_SEARCH_WINDOW_HOURS")
	if confluenceSearchWindowHoursEnv != "" {
		parseHours, err := strconv.Atoi(confluenceSearchWindowHoursEnv)
		if err != nil {
			log.Fatalf("failed to parse CONFLUENCE_SEARCH_WINDOW_HOURS: %v", err)
		}
		confluenceSearchWindow = time.Duration(parseHours) * time.Hour
	} else {
		confluenceSearchWindow = 8 * time.Hour
	}
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatalf("unable to load SDK config: %v", err)
	}
	cc, err := confluence.NewClient(ctx, atlassianDomain, cfg, secretName)
	if err != nil {
		log.Fatalf("failed to create confluence client: %v", err)
	}
	sqsClient := awsimplementation.NewSQSClient(cfg, queueURL)
	return cc, sqsClient
}

// handler is the Lambda entry point.
func handler(ctx context.Context) error {
	log.Println("Started")
	now := time.Now()
	results, err := confluenceClient.Search(ctx, now.Add(-confluenceSearchWindow), now)
	if err != nil {
		return fmt.Errorf("confluence search failed: %w", err)
	}
	if results.Size == 0 {
		log.Println("No results found.")
		return nil
	}
	log.Println("Results:")
	for _, result := range results.Results {
		if err := confluenceProcessor.ProcessResult(ctx, result); err != nil {
			return err
		}
	}
	return nil
}

// main starts the Lambda handler.
func main() {
	lambda.Start(handler)
}
