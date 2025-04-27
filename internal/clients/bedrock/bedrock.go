package bedrock

import (
	"context"
	"encoding/json"
	"fmt"
	"projectKnowledge/pkg/retry"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
)

// BedrockAPI abstracts the AWS Bedrock client for testability.
type BedrockAPI interface {
	InvokeModel(ctx context.Context, params *bedrockruntime.InvokeModelInput, optFns ...func(*bedrockruntime.Options)) (*bedrockruntime.InvokeModelOutput, error)
}

// Bedrock wraps the BedrockAPI and provides high-level operations.
type Bedrock struct {
	client BedrockAPI
}

func New(client BedrockAPI) *Bedrock {
	return &Bedrock{client: client}
}

// GenerateEmbedding calls the embedding model and returns the embedding vector.
func (b *Bedrock) GenerateEmbedding(ctx context.Context, text string, opts ...retry.Option) ([]float32, error) {
	options := &retry.RetryOptions{MaxRetries: 0}
	for _, o := range opts {
		o(options)
	}

	requestBody := struct {
		InputText string `json:"inputText"`
	}{InputText: text}
	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request body: %w", err)
	}
	input := &bedrockruntime.InvokeModelInput{
		ModelId: aws.String("amazon.titan-embed-text-v1"),
		Body:    jsonBody,
	}

	var resp *bedrockruntime.InvokeModelOutput
	for attempt := 0; attempt <= options.MaxRetries; attempt++ {
		resp, err = b.client.InvokeModel(ctx, input)
		if err == nil {
			break
		}
		if attempt == options.MaxRetries {
			return nil, fmt.Errorf("invoke model: %w", err)
		}
	}

	var result struct {
		Embedding []float32 `json:"embedding"`
	}
	err = json.Unmarshal(resp.Body, &result)
	if err != nil {
		return nil, fmt.Errorf("unmarshal embedding: %w", err)
	}
	return result.Embedding, nil
}

// ReasoningRequest calls a reasoning model and returns the parsed result.
func (b *Bedrock) ReasoningRequest(ctx context.Context, modelId string, body any, opts ...retry.Option) ([]byte, error) {
	options := &retry.RetryOptions{MaxRetries: 0}
	for _, o := range opts {
		o(options)
	}
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal request body: %w", err)
	}
	input := &bedrockruntime.InvokeModelInput{
		ModelId: aws.String(modelId),
		Body:    jsonBody,
	}

	var resp *bedrockruntime.InvokeModelOutput
	for attempt := 0; attempt <= options.MaxRetries; attempt++ {
		resp, err = b.client.InvokeModel(ctx, input)
		if err == nil {
			break
		}
		if attempt == options.MaxRetries {
			return nil, fmt.Errorf("invoke model: %w", err)
		}
	}
	return resp.Body, nil
}
