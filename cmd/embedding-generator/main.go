package main

import (
	"context"
	"log"
	"projectKnowledge/internal/awsimplementation"
	"projectKnowledge/internal/usecases/embeddinggenerator"
	"projectKnowledge/pkg/utils"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	opensearch "github.com/opensearch-project/opensearch-go/v2"
	opensearchapi "github.com/opensearch-project/opensearch-go/v2/opensearchapi"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
)

var embeddingGenerator *embeddinggenerator.EmbeddingGenerator
var sqsClient *awsimplementation.SQSClient

// openSearchClientWrapper implements the embeddinggenerator.OpenSearchClient interface
// by wrapping an *opensearch.Client.
type openSearchClientWrapper struct {
	client *opensearch.Client
}

func (w *openSearchClientWrapper) Do(ctx context.Context, req opensearchapi.Request) (*opensearchapi.Response, error) {
	return req.Do(ctx, w.client)
}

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

	bedrockClient := bedrockruntime.NewFromConfig(cfg)

	embeddingGenerator = embeddinggenerator.NewEmbeddingGenerator(bedrockClient, osWrapper, sqsClient)
}

func handler(ctx context.Context, sqsEvent events.SQSEvent) error {
	return embeddingGenerator.HandleSQSEvent(ctx, sqsEvent)
}

func main() {
	lambda.Start(handler)
}
