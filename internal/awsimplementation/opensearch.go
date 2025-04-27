package awsimplementation

import (
	"context"
	"fmt"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/aws"
	opensearch "github.com/opensearch-project/opensearch-go/v2"
	opensearchapi "github.com/opensearch-project/opensearch-go/v2/opensearchapi"
	requestsigner "github.com/opensearch-project/opensearch-go/v2/signer/awsv2"
)

// OpenSearchClientWrapper implements embeddinggenerator.OpenSearchClient by wrapping an *opensearch.Client.
type OpenSearchClientWrapper struct {
	client *opensearch.Client
}

// NewOpenSearchClientWrapper constructs an OpenSearchClientWrapper as embeddinggenerator.OpenSearchClient.
// It creates the signer and OpenSearch client internally.
func NewOpenSearchClientWrapper(cfg aws.Config, opensearchDomain string) (*OpenSearchClientWrapper, error) {
	signer, err := requestsigner.NewSignerWithService(cfg, "es")
	if err != nil {
		return nil, fmt.Errorf("failed to create OpenSearch signer: %w", err)
	}
	osClient, err := opensearch.NewClient(opensearch.Config{
		Addresses: []string{opensearchDomain},
		Signer:    signer,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create OpenSearch client: %w", err)
	}
	return &OpenSearchClientWrapper{client: osClient}, nil
}

func (w *OpenSearchClientWrapper) Do(ctx context.Context, req opensearchapi.Request) (*opensearchapi.Response, error) {
	return req.Do(ctx, w.client)
}

func (w *OpenSearchClientWrapper) Perform(req *http.Request) (*http.Response, error) {
	return w.client.Perform(req)
}
