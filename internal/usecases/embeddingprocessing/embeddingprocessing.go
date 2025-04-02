package embeddingprocessing

import (
	"context"
	"encoding/json"
	"fmt"
	embeddingdocument "projectKnowledge/internal/embedding-document"
	"projectKnowledge/internal/models"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	opensearch "github.com/opensearch-project/opensearch-go/v2"
	opensearchapi "github.com/opensearch-project/opensearch-go/v2/opensearchapi"
	requestsigner "github.com/opensearch-project/opensearch-go/v2/signer/awsv2"
)

type EmbeddingProcessor struct {
	bedrockClient     *bedrockruntime.Client
	openSearchClient  *opensearch.Client
	embeddingDocument *embeddingdocument.EmbeddingDocument
}

func NewEmbeddingProcessor(cfg aws.Config, opensearchDomain string) (*EmbeddingProcessor, error) {
	signer, err := requestsigner.NewSignerWithService(cfg, "es")
	if err != nil {
		return nil, err
	}
	osClient, err := opensearch.NewClient(opensearch.Config{
		Addresses: []string{opensearchDomain},
		Signer:    signer,
	})
	if err != nil {
		return nil, err
	}
	embeddingDocument, err := embeddingdocument.NewOpenSearch(cfg, opensearchDomain)
	if err != nil {
		return nil, err
	}
	return &EmbeddingProcessor{
		bedrockClient:     bedrockruntime.NewFromConfig(cfg),
		openSearchClient:  osClient,
		embeddingDocument: embeddingDocument,
	}, nil
}

func (ep *EmbeddingProcessor) ProcessUpdate(ctx context.Context, id string) error {
	// Fetch the document from OpenSearch
	getReq := &opensearchapi.GetRequest{
		Index:      "knowledge_base",
		DocumentID: id,
	}

	resp, err := getReq.Do(ctx, ep.openSearchClient)
	if err != nil {
		return fmt.Errorf("failed to get document from OpenSearch: %w", err)
	}
	defer resp.Body.Close()

	var document models.Document
	if err := json.NewDecoder(resp.Body).Decode(&document); err != nil {
		return fmt.Errorf("failed to decode document response: %w", err)
	}

	// Find similar documents using the stored vector
	relatedDocs, err := ep.embeddingDocument.SearchDocuments(ctx, document.Source.Vector, 0.7)
	if err != nil {
		return fmt.Errorf("find related documents: %w", err)
	}

	// TODO: Process relatedDocs as needed
	_ = relatedDocs // Temporary to avoid unused variable error

	return nil
}
