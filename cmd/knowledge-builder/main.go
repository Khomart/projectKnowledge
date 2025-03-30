package main

import (
	"context"
	"encoding/json"
	"log"
	"projectKnowledge/internal/models"
	"projectKnowledge/internal/usecases/knowledgebuilder"

	"github.com/aws/aws-sdk-go-v2/config"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
)

func handler(ctx context.Context, sqsEvent events.SQSEvent) error {
	log.Println("Start")
	log.Printf("found %d recccords", len(sqsEvent.Records))
	cfg, err := config.LoadDefaultConfig(ctx)

	builder := knowledgebuilder.NewKnowledgeBuilder(cfg)
	if err != nil {
		log.Printf("Failed to create knowledge builder: %s", err.Error())
		return err
	}
	for _, record := range sqsEvent.Records {
		var dataUpdate models.DataUpdate
		if err := json.Unmarshal([]byte(record.Body), &dataUpdate); err != nil {
			log.Printf("Failed to unmarshal event's body: %s", err.Error())
			return err
		}
		log.Printf("unmarshalled record's body, %s", dataUpdate.Body)
		switch dataUpdate.Type {
		case models.SourceTypeConfluence:
			builder.ProcessConfluenceUpdate(ctx, record.Body, dataUpdate.Type)
			log.Println("Processing create")
		case models.SourceTypeJira:
			log.Println("Not implemented Jira")
		case models.SourceTypeSlack:
			log.Println("Not implemented Slack")
		case models.SourceTypeZoom:
			log.Println("Not implemented Zoom")
		default:
			log.Printf("Unknown data update type: %s", dataUpdate.Type)
			return nil
		}
	}
	return nil
}
func main() {
	lambda.Start(handler)
}
