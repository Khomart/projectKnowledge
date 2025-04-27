package embeddingprocessing

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	embeddingdocument "projectKnowledge/internal/embedding-document"
	"projectKnowledge/internal/models"
	"strings"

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
		MaxTokens:   1000,
	}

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
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(resp.Body, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal Bedrock response: %w", err)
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

func (ep *EmbeddingProcessor) ProcessUpdate(ctx context.Context, id string) error {
	log.Printf("Starting to process update for document ID: %s", id)

	// Fetch the document from OpenSearch
	getReq := &opensearchapi.GetRequest{
		Index:      "knowledge_base",
		DocumentID: id,
	}

	log.Printf("Fetching document from OpenSearch with ID: %s", id)
	resp, err := getReq.Do(ctx, ep.openSearchClient)
	if err != nil {
		return fmt.Errorf("failed to get document from OpenSearch: %w", err)
	}
	defer resp.Body.Close()

	var document models.Document
	if err := json.NewDecoder(resp.Body).Decode(&document); err != nil {
		return fmt.Errorf("failed to decode document response: %w", err)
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
	analysis, err := ep.analyzeGaps(ctx, &document, relatedDocs)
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

	// Marshal the update body to JSON
	updateJSON, err := json.Marshal(updateBody)
	if err != nil {
		return fmt.Errorf("failed to marshal update body: %w", err)
	}

	// Create and execute the update request
	updateReq := &opensearchapi.UpdateRequest{
		Index:      "knowledge_base",
		DocumentID: id,
		Body:       bytes.NewReader(updateJSON),
	}

	resp, err = updateReq.Do(ctx, ep.openSearchClient)
	if err != nil {
		return fmt.Errorf("failed to update document in OpenSearch: %w", err)
	}
	defer resp.Body.Close()

	return nil
}
