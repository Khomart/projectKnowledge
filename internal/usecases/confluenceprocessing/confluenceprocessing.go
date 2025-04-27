package confluenceprocessing

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"projectKnowledge/internal/confluence"
	"projectKnowledge/internal/models"
	"projectKnowledge/pkg/utils"

	"github.com/gofrs/uuid"
)

// ConfluenceProcessor defines the interface for processing Confluence updates.
type ConfluenceProcessor interface {
	ProcessResult(ctx context.Context, result confluence.ConfluenceSearchResultItem) error
}

// processor implements ConfluenceProcessor.
type processor struct {
	confluenceClient *confluence.Client
	sqsClient        SQSClient
}

// SQSClient is an interface for sending messages to SQS (for testability).
type SQSClient interface {
	SendMessage(ctx context.Context, message string) error
}

// NewConfluenceProcessor constructs a new ConfluenceProcessor.
func NewConfluenceProcessor(confluenceClient *confluence.Client, sqsClient SQSClient) ConfluenceProcessor {
	return &processor{
		confluenceClient: confluenceClient,
		sqsClient:        sqsClient,
	}
}

// ProcessResult fetches the page, compresses, serializes, and sends to SQS.
func (p *processor) ProcessResult(ctx context.Context, result confluence.ConfluenceSearchResultItem) error {
	log.Printf("Getting page ID: %s", result.ID)
	page, err := p.confluenceClient.GetPage(ctx, result.ID)
	if err != nil {
		return fmt.Errorf("failed to get page: %w", err)
	}
	compressed, err := utils.CompressMessage(page)
	if err != nil {
		return fmt.Errorf("failed to compress page: %w", err)
	}
	uuid, err := uuid.NewV4()
	if err != nil {
		return fmt.Errorf("failed to generate UUID: %w", err)
	}
	dataUpdate := models.DataUpdate{
		Type: models.SourceTypeConfluence,
		Body: compressed,
		ID:   uuid.String(),
	}
	serialized, err := json.Marshal(dataUpdate)
	if err != nil {
		return fmt.Errorf("failed to serialize data update: %w", err)
	}
	log.Printf("Serialized data: %s", serialized)
	if err := p.sqsClient.SendMessage(ctx, string(serialized)); err != nil {
		return fmt.Errorf("failed to send message to SQS: %w", err)
	}
	log.Printf("Sent page '%s' to SQS", result.Title)
	log.Printf("Title: %s", result.Title)
	log.Println("---")
	return nil
}
