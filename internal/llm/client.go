package llm

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/valyala/fasthttp"
)

// OpenRouterClient implements the Client interface for OpenRouter API
type OpenRouterClient struct {
	config *LLMConfig
	client *fasthttp.Client
}

// NewOpenRouterClient creates a new OpenRouter client
func NewOpenRouterClient(config *LLMConfig) *OpenRouterClient {
	client := &fasthttp.Client{
		ReadTimeout:  config.Timeout,
		WriteTimeout: config.Timeout,
	}

	return &OpenRouterClient{
		config: config,
		client: client,
	}
}

// GenerateText generates text using OpenRouter API
func (c *OpenRouterClient) GenerateText(opts TextGenerationOptions) (string, error) {
	return c.GenerateTextWithModel(c.config.Model, opts)
}

// GenerateTextStream generates text with streaming responses
func (c *OpenRouterClient) GenerateTextStream(opts TextGenerationOptions, onChunk func(string) error) (string, error) {
	return c.GenerateTextStreamWithModel(c.config.Model, opts, onChunk)
}

// GenerateTextWithModel generates text using a specific model
func (c *OpenRouterClient) GenerateTextWithModel(model string, opts TextGenerationOptions) (string, error) {
	promptBuilder := NewPromptBuilder()
	promptBuilder.ValidateOptions(&opts)

	systemPrompt := promptBuilder.buildSystemPrompt(opts)
	userPrompt := promptBuilder.buildUserPrompt(opts)

	request := Request{
		Model: model,
		Messages: []Message{
			{Role: RoleSystem, Content: systemPrompt},
			{Role: RoleUser, Content: userPrompt},
		},
		MaxTokens:   c.config.MaxTokens,
		Temperature: c.config.Temperature,
		TopP:        c.config.TopP,
		Stream:      false,
	}

	var response Response
	var lastErr error

	for attempt := 0; attempt < c.config.RetryAttempts; attempt++ {
		if attempt > 0 {
			time.Sleep(c.config.RetryDelay)
		}

		response, lastErr = c.makeRequest(request)
		if lastErr == nil {
			break
		}

		// Don't retry on certain errors
		if c.isNonRetryableError(lastErr) {
			break
		}
	}

	if lastErr != nil {
		return "", fmt.Errorf("failed to generate text after %d attempts: %w", c.config.RetryAttempts, lastErr)
	}

	if len(response.Choices) == 0 {
		return "", fmt.Errorf("no choices returned in response")
	}

	text := response.Choices[0].Message.Content
	return c.cleanGeneratedText(text), nil
}

// GenerateTextStreamWithModel generates text using a specific model with streaming
func (c *OpenRouterClient) GenerateTextStreamWithModel(model string, opts TextGenerationOptions, onChunk func(string) error) (string, error) {
	promptBuilder := NewPromptBuilder()
	promptBuilder.ValidateOptions(&opts)

	systemPrompt := promptBuilder.buildSystemPrompt(opts)
	userPrompt := promptBuilder.buildUserPrompt(opts)

	request := Request{
		Model: model,
		Messages: []Message{
			{Role: RoleSystem, Content: systemPrompt},
			{Role: RoleUser, Content: userPrompt},
		},
		MaxTokens:   c.config.MaxTokens,
		Temperature: c.config.Temperature,
		TopP:        c.config.TopP,
		Stream:      true, // Enable streaming
	}

	var lastErr error

	for attempt := 0; attempt < c.config.RetryAttempts; attempt++ {
		if attempt > 0 {
			time.Sleep(c.config.RetryDelay)
		}

		text, err := c.makeStreamingRequest(request, onChunk)
		if err == nil {
			return text, nil
		}
		lastErr = err

		// Don't retry on certain errors
		if c.isNonRetryableError(err) {
			break
		}
	}

	return "", fmt.Errorf("failed to generate text after %d attempts: %w", c.config.RetryAttempts, lastErr)
}

// makeStreamingRequest makes a streaming HTTP request to the OpenRouter API
func (c *OpenRouterClient) makeStreamingRequest(request Request, onChunk func(string) error) (string, error) {
	url := c.config.BaseURL + "/chat/completions"

	jsonData, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req := fasthttp.AcquireRequest()
	defer fasthttp.ReleaseRequest(req)

	req.SetRequestURI(url)
	req.Header.SetMethod("POST")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.config.APIKey)
	req.Header.Set("HTTP-Referer", "https://github.com/cengizhankose/bubble-writer")
	req.Header.Set("X-Title", "Bubble Writer")
	req.Header.Set("Accept", "text/event-stream")
	req.SetBody(jsonData)

	resp := fasthttp.AcquireResponse()
	defer fasthttp.ReleaseResponse(resp)

	if err := c.client.Do(req, resp); err != nil {
		return "", fmt.Errorf("HTTP request failed: %w", err)
	}

	if resp.StatusCode() != http.StatusOK {
		body := string(resp.Body())
		return "", fmt.Errorf("API request failed with status %d: %s", resp.StatusCode(), body)
	}

	// Process streaming response
	return c.processStreamingResponse(resp.Body(), onChunk)
}

// processStreamingResponse processes Server-Sent Events (SSE) response
func (c *OpenRouterClient) processStreamingResponse(body []byte, onChunk func(string) error) (string, error) {
	var fullText strings.Builder

	scanner := bufio.NewScanner(bytes.NewReader(body))
	for scanner.Scan() {
		line := scanner.Text()

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}

		// Process SSE data lines
		if strings.HasPrefix(line, "data: ") {
			data := strings.TrimPrefix(line, "data: ")

			// Handle end of stream
			if data == "[DONE]" {
				break
			}

			// Parse JSON chunk
			var chunk StreamResponse
			if err := json.Unmarshal([]byte(data), &chunk); err != nil {
				continue // Skip malformed chunks
			}

			// Extract content from choices
			if len(chunk.Choices) > 0 && chunk.Choices[0].Delta.Content != "" {
				content := chunk.Choices[0].Delta.Content
				fullText.WriteString(content)

				// Call the chunk callback
				if onChunk != nil {
					if err := onChunk(content); err != nil {
						return "", fmt.Errorf("chunk callback failed: %w", err)
					}
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("error reading streaming response: %w", err)
	}

	return c.cleanGeneratedText(fullText.String()), nil
}

// GetModels returns available models from OpenRouter
func (c *OpenRouterClient) GetModels() ([]Model, error) {
	url := c.config.BaseURL + "/models"

	req := fasthttp.AcquireRequest()
	defer fasthttp.ReleaseRequest(req)

	req.SetRequestURI(url)
	req.Header.SetMethod("GET")
	req.Header.Set("Authorization", "Bearer "+c.config.APIKey)
	req.Header.Set("HTTP-Referer", "https://github.com/cengizhankose/bubble-writer")
	req.Header.Set("X-Title", "Bubble Writer")

	resp := fasthttp.AcquireResponse()
	defer fasthttp.ReleaseResponse(resp)

	if err := c.client.Do(req, resp); err != nil {
		return nil, fmt.Errorf("failed to fetch models: %w", err)
	}

	if resp.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode(), string(resp.Body()))
	}

	var modelsResponse struct {
		Data []struct {
			ID          string  `json:"id"`
			Name        string  `json:"name"`
			Description string  `json:"description"`
			Pricing     struct {
				Prompt     float64 `json:"prompt"`
				Completion float64 `json:"completion"`
			} `json:"pricing"`
		} `json:"data"`
	}

	if err := json.Unmarshal(resp.Body(), &modelsResponse); err != nil {
		return nil, fmt.Errorf("failed to unmarshal models response: %w", err)
	}

	models := make([]Model, len(modelsResponse.Data))
	for i, modelData := range modelsResponse.Data {
		models[i] = Model{
			ID:          modelData.ID,
			Name:        modelData.Name,
			Description: modelData.Description,
			Pricing: Pricing{
				Prompt:     modelData.Pricing.Prompt,
				Completion: modelData.Pricing.Completion,
			},
			Free: modelData.Pricing.Prompt == 0 && modelData.Pricing.Completion == 0,
		}
	}

	return models, nil
}

// GetModel returns a specific model by ID
func (c *OpenRouterClient) GetModel(id string) (*Model, error) {
	models, err := c.GetModels()
	if err != nil {
		return nil, err
	}

	for _, model := range models {
		if model.ID == id {
			return &model, nil
		}
	}

	return nil, fmt.Errorf("model not found: %s", id)
}

// HealthCheck checks if the OpenRouter API is accessible
func (c *OpenRouterClient) HealthCheck() error {
	if c.config.APIKey == "" {
		return fmt.Errorf("API key is not configured")
	}

	// Try to fetch models as a health check
	_, err := c.GetModels()
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}

	return nil
}

// GetConfig returns the current configuration
func (c *OpenRouterClient) GetConfig() *LLMConfig {
	return c.config
}

// SetConfig updates the configuration
func (c *OpenRouterClient) SetConfig(config *LLMConfig) error {
	if err := c.validateConfig(config); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	c.config = config

	// Update client timeouts
	c.client.ReadTimeout = config.Timeout
	c.client.WriteTimeout = config.Timeout

	return nil
}

// makeRequest makes an HTTP request to the OpenRouter API
func (c *OpenRouterClient) makeRequest(request Request) (Response, error) {
	url := c.config.BaseURL + "/chat/completions"

	jsonData, err := json.Marshal(request)
	if err != nil {
		return Response{}, fmt.Errorf("failed to marshal request: %w", err)
	}

	req := fasthttp.AcquireRequest()
	defer fasthttp.ReleaseRequest(req)

	req.SetRequestURI(url)
	req.Header.SetMethod("POST")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.config.APIKey)
	req.Header.Set("HTTP-Referer", "https://github.com/cengizhankose/bubble-writer")
	req.Header.Set("X-Title", "Bubble Writer")
	req.SetBody(jsonData)

	resp := fasthttp.AcquireResponse()
	defer fasthttp.ReleaseResponse(resp)

	if err := c.client.Do(req, resp); err != nil {
		return Response{}, fmt.Errorf("HTTP request failed: %w", err)
	}

	if resp.StatusCode() != http.StatusOK {
		body := string(resp.Body())
		return Response{}, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode(), body)
	}

	var response Response
	if err := json.Unmarshal(resp.Body(), &response); err != nil {
		return Response{}, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return response, nil
}

// validateConfig validates the LLM configuration
func (c *OpenRouterClient) validateConfig(config *LLMConfig) error {
	if config.APIKey == "" {
		return fmt.Errorf("API key is required")
	}
	if config.BaseURL == "" {
		return fmt.Errorf("base URL is required")
	}
	if config.Model == "" {
		return fmt.Errorf("model is required")
	}
	if config.Timeout <= 0 {
		return fmt.Errorf("timeout must be positive")
	}
	if config.MaxTokens <= 0 {
		return fmt.Errorf("max tokens must be positive")
	}
	if config.Temperature < 0 || config.Temperature > 2 {
		return fmt.Errorf("temperature must be between 0 and 2")
	}
	if config.TopP < 0 || config.TopP > 1 {
		return fmt.Errorf("top_p must be between 0 and 1")
	}
	if config.RetryAttempts < 0 {
		return fmt.Errorf("retry attempts must be non-negative")
	}
	if config.RetryDelay < 0 {
		return fmt.Errorf("retry delay must be non-negative")
	}

	return nil
}

// isNonRetryableError checks if an error should not be retried
func (c *OpenRouterClient) isNonRetryableError(err error) bool {
	errStr := err.Error()

	// Don't retry on authentication errors
	if contains(errStr, "invalid_auth") || contains(errStr, "401") {
		return true
	}

	// Don't retry on invalid request errors
	if contains(errStr, "invalid_request") || contains(errStr, "400") {
		return true
	}

	// Don't retry on model not found errors
	if contains(errStr, "model_not_found") || contains(errStr, "404") {
		return true
	}

	// Don't retry on insufficient quota errors
	if contains(errStr, "insufficient_quota") || contains(errStr, "402") {
		return true
	}

	return false
}

// cleanGeneratedText cleans up the generated text
func (c *OpenRouterClient) cleanGeneratedText(text string) string {
	// Remove excessive whitespace
	text = strings.TrimSpace(text)

	// Remove quotes around the text if present
	if len(text) > 1 {
		if (text[0] == '"' && text[len(text)-1] == '"') ||
		   (text[0] == '\'' && text[len(text)-1] == '\'') {
			text = text[1 : len(text)-1]
			text = strings.TrimSpace(text)
		}
	}

	// Remove common AI response prefixes
	prefixesToRemove := []string{
		"Here is a typing practice text:",
		"Here's a typing practice text:",
		"Below is a typing practice text:",
		"Practice text:",
		"Typing practice:",
	}

	for _, prefix := range prefixesToRemove {
		if strings.HasPrefix(text, prefix) {
			text = strings.TrimSpace(text[len(prefix):])
			// Remove leading colon if present
			if len(text) > 0 && text[0] == ':' {
				text = strings.TrimSpace(text[1:])
			}
			break
		}
	}

	return text
}

// contains checks if a string contains a substring (case-insensitive)
func contains(s, substr string) bool {
	return bytes.Contains(bytes.ToLower([]byte(s)), bytes.ToLower([]byte(substr)))
}

// DefaultOpenRouterConfig returns a default configuration for OpenRouter
func DefaultOpenRouterConfig(apiKey string) *LLMConfig {
	return &LLMConfig{
		Provider:      "openrouter",
		Model:         "meta-llama/llama-3.1-8b-instruct:free",
		APIKey:        apiKey,
		BaseURL:       "https://openrouter.ai/api/v1",
		Timeout:       DefaultTimeout,
		MaxTokens:     DefaultMaxTokens,
		Temperature:   DefaultTemperature,
		TopP:          DefaultTopP,
		CacheConfig: CacheConfig{
			Enabled: true,
			TTL:     DefaultCacheTTL,
			MaxSize: DefaultMaxCacheSize,
		},
		RetryAttempts: DefaultRetryAttempts,
		RetryDelay:    DefaultRetryDelay,
	}
}