package main

import (
	"context"
	"log"
	"projectKnowledge/internal/awsimplementation"
	embeddingdocument "projectKnowledge/internal/embedding-document"
	"projectKnowledge/internal/usecases/embeddinggenerator"
	"projectKnowledge/pkg/utils"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"

	"projectKnowledge/internal/clients/bedrock"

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
	queueURL := utils.MustGetenv("EMBEDDING_QUEUE_URL")
	sqsClient = awsimplementation.NewSQSClient(cfg, queueURL)

	opensearchDomain := utils.MustGetenv("OPENSEARCH_DOMAIN")

	osWrapper, err := awsimplementation.NewOpenSearchClientWrapper(cfg, opensearchDomain)
	if err != nil {
		log.Printf("Failed to create OpenSearch client: %s", err.Error())
		panic(err)
	}
	// Inject the OpenSearch client as an interface
	embeddingDocument := embeddingdocument.NewEmbeddingDocument(osWrapper)

	bedrockClient := bedrockruntime.NewFromConfig(cfg)
	bedrockWrapper := bedrock.New(bedrockClient)

	embeddingGenerator = embeddinggenerator.NewEmbeddingGenerator(bedrockWrapper, embeddingDocument, sqsClient)
}

func handler(ctx context.Context, sqsEvent events.SQSEvent) error {
	return embeddingGenerator.HandleSQSEvent(ctx, sqsEvent)
}

func main() {
	lambda.Start(handler)
}
