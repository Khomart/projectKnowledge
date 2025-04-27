// Package embeddingprocessing provides the usecase logic for gap analysis and embedding processing for documents.
package embeddingprocessing

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"projectKnowledge/internal/models"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
)

// BedrockClient abstracts the Bedrock model invocation for testability.
// It is implemented by the real Bedrock client and can be mocked in tests.
type BedrockClient interface {
	// InvokeModel calls the Bedrock model with the given input and returns the output.
	InvokeModel(ctx context.Context, params *bedrockruntime.InvokeModelInput, optFns ...func(*bedrockruntime.Options)) (*bedrockruntime.InvokeModelOutput, error)
}

type EmbeddingDocument interface {
	GetDocument(ctx context.Context, id string) (*models.Document, error)
	UpdateDocument(ctx context.Context, id string, updateBody map[string]interface{}) error
	SearchSimilar(ctx context.Context, vector []float32, threshold float32) ([]models.DocumentVector, error)
}

// EmbeddingProcessor handles gap analysis and embedding processing for documents.
type EmbeddingProcessor struct {
	bedrockClient     BedrockClient
	embeddingDocument EmbeddingDocument
}

// NewEmbeddingProcessor constructs a new EmbeddingProcessor with all dependencies injected.
func NewEmbeddingProcessor(bedrockClient BedrockClient, embeddingDocument EmbeddingDocument) *EmbeddingProcessor {
	return &EmbeddingProcessor{
		bedrockClient:     bedrockClient,
		embeddingDocument: embeddingDocument,
	}
}

// ProcessUpdate processes a document update by fetching the document, finding similar documents,
// performing gap analysis, and updating the document in OpenSearch.
func (ep *EmbeddingProcessor) ProcessUpdate(ctx context.Context, id string) error {
	log.Printf("Starting to process update for document ID: %s", id)

	log.Printf("Fetching document from OpenSearch with ID: %s", id)
	document, err := ep.embeddingDocument.GetDocument(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get document from OpenSearch: %w", err)
	}

	log.Printf("Successfully retrieved document: ID=%s, Content length=%d, Vector length=%d",
		document.ID,
		len(document.Source.Content),
		len(document.Source.Vector))

	// Find similar documents using the stored vector
	log.Printf("Searching for similar documents with vector length: %d", len(document.Source.Vector))
	relatedDocs, err := ep.embeddingDocument.SearchSimilar(ctx, document.Source.Vector, 0.7)
	if err != nil {
		return fmt.Errorf("find related documents: %w", err)
	}

	log.Printf("Found %d related documents with similarity score >= 0.7", len(relatedDocs))
	for i, doc := range relatedDocs {
		log.Printf("Related document %d: ID=%s, Score=%.2f, Content length=%d",
			i+1, doc.ID, doc.Score, len(doc.Content))
	}

	// Analyze the documents and identify gaps
	log.Printf("Starting gap analysis for document %s", id)
	analysis, err := ep.analyzeGaps(ctx, document, relatedDocs)
	if err != nil {
		return fmt.Errorf("analyze gaps: %w", err)
	}

	// Log the analysis results
	log.Printf("Gap Analysis for document %s:", id)
	log.Printf("Missing Topics (%d): %v", len(analysis.MissingTopics), analysis.MissingTopics)
	log.Printf("Suggestions (%d): %v", len(analysis.Questions), analysis.Questions)

	// Prepare the update payload
	updateBody := map[string]interface{}{
		"doc": map[string]interface{}{
			"gap_analysis": analysis,
		},
	}

	err = ep.embeddingDocument.UpdateDocument(ctx, id, updateBody)
	if err != nil {
		return fmt.Errorf("update document: %w", err)
	}

	return nil
}

// analyzeGaps analyzes the original document and related documents to identify gaps and suggestions.
func (ep *EmbeddingProcessor) analyzeGaps(ctx context.Context, originalDoc *models.Document, relatedDocs []models.DocumentVector) (*models.GapAnalysis, error) {
	// Prepare the prompt for Bedrock
	prompt := fmt.Sprintf(`Analyze the following documents and identify potential gaps in the original document:

Original Document:
%s

Related Documents:
%s

Please identify:
1. Topics that are covered in related documents but missing in the original document
2. 3 best matching questions that should be answered by the original document

Format the response as a JSON object with two arrays:
- missing_topics: List of topics that should be added
- questions: List of specific suggestions for improvement`,
		originalDoc.Source.Content,
		func() string {
			var content strings.Builder
			for _, doc := range relatedDocs {
				content.WriteString(fmt.Sprintf("\nDocument (Score: %.2f):\n%s\n", doc.Score, doc.Content))
			}
			return content.String()
		}())

	// Call Bedrock to analyze the documents
	requestBody := struct {
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
		Temperature float64 `json:"temperature"`
		MaxTokens   int     `json:"max_tokens"`
	}{
		Messages: []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		}{
			{
				Role:    "user",
				Content: prompt,
			},
		},
		Temperature: 0.7,
	}

	maxTokens := 1000
	maxRetries := 3
	for attempt := 0; attempt <= maxRetries; attempt++ {
		requestBody.MaxTokens = maxTokens

		jsonBody, err := json.Marshal(requestBody)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}

		input := &bedrockruntime.InvokeModelInput{
			ModelId: aws.String("us.deepseek.r1-v1:0"),
			Body:    jsonBody,
		}

		resp, err := ep.bedrockClient.InvokeModel(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("failed to invoke Bedrock model: %w", err)
		}
		log.Printf("response body: %s", resp.Body)

		var result struct {
			Choices []struct {
				Message struct {
					Content          string `json:"content"`
					ReasoningContent string `json:"reasoning_content"`
				} `json:"message"`
				StopReason string `json:"stop_reason,omitempty"`
			} `json:"choices"`
		}

		if err := json.Unmarshal(resp.Body, &result); err != nil {
			return nil, fmt.Errorf("failed to unmarshal Bedrock response: %w", err)
		}

		if result.Choices[0].StopReason == "length" && attempt < maxRetries {
			log.Printf("Warning: LLM output was truncated due to max token limit. Retrying with higher limit (%d), (attempt %d)...", maxTokens, attempt+1)
			maxTokens *= 2 // Double the limit, or set to a higher value as needed
			continue
		}

		log.Printf("result's completion: %s", result.Choices[0].Message.Content)

		// Extract the JSON part from the completion
		jsonStart := strings.Index(result.Choices[0].Message.Content, "{")
		jsonEnd := strings.LastIndex(result.Choices[0].Message.Content, "}")
		if jsonStart == -1 || jsonEnd == -1 {
			return nil, fmt.Errorf("invalid response format from Bedrock")
		}

		var analysis models.GapAnalysis
		if err := json.Unmarshal([]byte(result.Choices[0].Message.Content[jsonStart:jsonEnd+1]), &analysis); err != nil {
			return nil, fmt.Errorf("failed to unmarshal analysis: %w", err)
		}

		return &analysis, nil
	}

	return nil, fmt.Errorf("exceeded max retries due to LLM output truncation")
}
