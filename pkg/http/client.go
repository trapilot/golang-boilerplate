package http

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Config holds the configuration for the HTTP client.
type Config struct {
	BaseURL string        `yaml:"base_url"`
	Timeout time.Duration `yaml:"timeout"`
}

// Client defines the interface for a generic HTTP client.
type Client interface {
	Get(ctx context.Context, path string, response interface{}) error
	Post(ctx context.Context, path string, request, response interface{}) error
	Put(ctx context.Context, path string, request, response interface{}) error
	Delete(ctx context.Context, path string, response interface{}) error
}

// httpClient implements the Client interface.
type httpClient struct {
	client *http.Client
	config Config
}

// NewClient creates a new HTTP client.
func NewClient(cfg Config) Client {
	return &httpClient{
		client: &http.Client{
			Timeout: cfg.Timeout,
		},
		config: cfg,
	}
}

// doRequest performs the HTTP request and unmarshals the response.
func (c *httpClient) doRequest(ctx context.Context, method, path string, requestBody interface{}, response interface{}) error {
	var reqBodyBytes []byte
	var err error

	if requestBody != nil {
		reqBodyBytes, err = json.Marshal(requestBody)
		if err != nil {
			return fmt.Errorf("failed to marshal request body: %w", err)
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, path, bytes.NewBuffer(reqBodyBytes))
	if err != nil {
		return fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Set common headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	// Get request info from context to propagate headers for tracing and security
	// requestInfo := state.GetRequestInfo(ctx)

	// Propagate X-Request-ID
	// if requestInfo.RequestID != "" {
	// 	req.Header.Set("X-Request-ID", requestInfo.RequestID)
	// }

	// Set internal API Key for service-to-service authentication
	// if c.config.APIKey != "" {
	// 	req.Header.Set("X-API-Key", c.config.APIKey)
	// }

	// Add X-Timestamp and X-Signature for internal service-to-service security
	timestamp := time.Now().Unix()
	req.Header.Set("X-Timestamp", fmt.Sprintf("%d", timestamp))

	// Data to sign: Method + Path + Timestamp + Body
	// dataToSign := fmt.Sprintf("%s%s%d%s", method, path, timestamp, string(reqBodyBytes))
	// h := hmac.New(sha256.New, []byte(c.config.APIKey)) // Using APIKey as signature secret for simplicity
	// h.Write([]byte(dataToSign))
	// signature := hex.EncodeToString(h.Sum(nil))
	// req.Header.Set("X-Signature", signature)

	// Perform the request
	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to perform HTTP request: %w", err)
	}
	defer resp.Body.Close()

	// Read the response body
	respBodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	// Check for non-2xx status codes
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// Attempt to unmarshal error response if it's a JSON structure
		var errorResponse struct {
			StatusCode int    `json:"statusCode"`
			Message    string `json:"message"`
			Error      string `json:"error"`
		}
		if err := json.Unmarshal(respBodyBytes, &errorResponse); err == nil {
			// If unmarshalling successful, return a more specific error
			return fmt.Errorf("API call failed with status %d: %s (details: %s)", errorResponse.StatusCode, errorResponse.Message, errorResponse.Error)
		}
		// Fallback for non-JSON or unexpected error responses
		return fmt.Errorf("API call failed with status %d: %s", resp.StatusCode, string(respBodyBytes))
	}

	// Unmarshal the successful response
	if response != nil {
		if err := json.Unmarshal(respBodyBytes, response); err != nil {
			return fmt.Errorf("failed to unmarshal response body: %w", err)
		}
	}

	return nil
}

// Get performs a GET request.
func (c *httpClient) Get(ctx context.Context, path string, response interface{}) error {
	return c.doRequest(ctx, http.MethodGet, path, nil, response)
}

// Post performs a POST request.
func (c *httpClient) Post(ctx context.Context, path string, request, response interface{}) error {
	return c.doRequest(ctx, http.MethodPost, path, request, response)
}

// Put performs a PUT request.
func (c *httpClient) Put(ctx context.Context, path string, request, response interface{}) error {
	return c.doRequest(ctx, http.MethodPut, path, request, response)
}

// Delete performs a DELETE request.
func (c *httpClient) Delete(ctx context.Context, path string, response interface{}) error {
	return c.doRequest(ctx, http.MethodDelete, path, nil, response)
}
