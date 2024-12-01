// pkg/confluence/client.go
package confluence

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

type Credentials struct {
	Email    string `json:"email"`
	APIToken string `json:"api_token"`
}

type Client struct {
	httpClient         *http.Client
	baseURL            string
	atlassianDomain    string
	authorizationToken string
}

type queryParam struct {
	key   string
	value string
}

const (
	searchURLString    = `rest/api/content/search`
	cqlParameterString = `type=page AND lastmodified >= "%s" AND lastmodified<="%s" ORDER BY lastmodified ASC`
	pageURL            = "api/v2/pages/%s?expand=body.storage"
	baseURL            = "https://%s.atlassian.net/wiki"
)

func NewClient(ctx context.Context, atlassianDomain string, cfg aws.Config) (*Client, error) {
	authorizationToken, err := authorizationToken(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to get credentials: %w", err)
	}
	client := &Client{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		baseURL:            fmt.Sprintf(baseURL, atlassianDomain),
		authorizationToken: authorizationToken,
		atlassianDomain:    atlassianDomain,
	}

	return client, nil
}

func authorizationToken(ctx context.Context, cfg aws.Config) (string, error) {
	svc := secretsmanager.NewFromConfig(cfg)

	secretName := "confluence/api-credentials"
	result, err := svc.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId: &secretName,
	})
	if err != nil {
		return "", fmt.Errorf("failed to get secret value: %w", err)
	}

	var creds Credentials
	err = json.Unmarshal([]byte(*result.SecretString), &creds)
	if err != nil || creds.APIToken == "" || creds.Email == "" {
		return "", fmt.Errorf("failed to unmarshal credentials: %w", err)
	}
	credentials := fmt.Sprintf("%s:%s", creds.Email, creds.APIToken)

	// Encode the credentials to Base64
	encodedCredentials := base64.StdEncoding.EncodeToString([]byte(credentials))

	// Return the Basic Auth token
	return encodedCredentials, nil
}

func (c *Client) Search(ctx context.Context, from, to time.Time) (*SearchResult, error) {
	cqlParameter := fmt.Sprintf(cqlParameterString, from.Format("2006-01-02 15:04"), to.Format("2006-01-02 15:04"))
	fmt.Printf("query after formatting: %s\n", cqlParameter)

	resp, err := c.makeRequest(ctx, http.MethodGet, searchURLString, nil, queryParam{"cql", cqlParameter})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	fmt.Printf("Response: %v\n", resp)

	var searchResults SearchResult
	if err := json.NewDecoder(resp.Body).Decode(&searchResults); err != nil {
		return nil, fmt.Errorf("failed to decode search results: %w", err)
	}
	fmt.Printf("searchResults size: %v\n", searchResults.Size)
	for _, result := range searchResults.Results {
		fmt.Printf("result: %v\n", result)
		fmt.Printf("ID: %s\n", result.ID)
		fmt.Printf("Title: %s\n", result.Title)
		fmt.Printf("Type: %s\n", result.Type)
		fmt.Printf("Status: %s\n", result.Status)

		fmt.Printf("--------------------\n")

	}

	return &searchResults, nil
}

func (c *Client) GetPage(ctx context.Context, pageID string) (*ConfluencePage, error) {
	endpoint := fmt.Sprintf(pageURL, pageID)
	fmt.Printf("getting page: %s\n", pageID)
	resp, err := c.makeRequest(ctx, http.MethodGet, endpoint, nil)
	fmt.Print("returned\n")
	fmt.Printf("resp %v\n", resp)

	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var page ConfluencePage
	if err := json.NewDecoder(resp.Body).Decode(&page); err != nil {
		return nil, fmt.Errorf("failed to decode page: %w", err)
	}
	fmt.Print("page:\n")
	fmt.Println(page.Body)

	return &page, nil
}

func (c *Client) makeRequest(ctx context.Context, method, endpoint string, body interface{}, params ...queryParam) (*http.Response, error) {
	combinedURL := fmt.Sprintf("%s/%s", c.baseURL, endpoint)

	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, combinedURL, bodyReader)
	if params != nil {
		values := make([]string, 0, len(params))
		for _, param := range params {
			// Use url.QueryEscape instead of directly adding to Query
			escapedValue := url.QueryEscape(param.value)
			// Replace '+' with '%20'
			escapedValue = strings.ReplaceAll(escapedValue, "+", "%20")
			escapedValue = strings.ReplaceAll(escapedValue, "%3D", "=")
			values = append(values, fmt.Sprintf("%s=%s", param.key, escapedValue))
		}
		req.URL.RawQuery = strings.Join(values, "&")
		// req.URL.RawQuery = strings.ReplaceAll(req.URL.RawQuery, "%3D", "=")

		fmt.Println("Query that was encoded ", req.URL.RawQuery)
	}
	// if params != nil {
	// 	q := req.URL.Query()
	// 	for _, param := range params {
	// 		q.Add(param.key, param.value)
	// 	}
	// 	req.URL.RawQuery = q.Encode()
	// 	fmt.Println("Query that was encoded ", req.URL.RawQuery)
	// }
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers
	req.Header.Set("Authorization", fmt.Sprintf("Basic %s", c.authorizationToken))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	return resp, nil
}
