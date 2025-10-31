package llm

import (
	"time"
)

// Model represents an AI model available for text generation
type Model struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Pricing     Pricing `json:"pricing"`
	Free        bool    `json:"free"`
}

// Pricing represents the pricing information for a model
type Pricing struct {
	Prompt     float64 `json:"prompt"`
	Completion float64 `json:"completion"`
}

// Request represents a text generation request
type Request struct {
	Model       string            `json:"model"`
	Messages    []Message         `json:"messages"`
	MaxTokens   int               `json:"max_tokens,omitempty"`
	Temperature float64           `json:"temperature,omitempty"`
	TopP        float64           `json:"top_p,omitempty"`
	Stream      bool              `json:"stream,omitempty"`
	Stop        []string          `json:"stop,omitempty"`
	System      string            `json:"system,omitempty"`
	Seed        int               `json:"seed,omitempty"`
}

// Message represents a chat message
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Response represents the response from the LLM API
type Response struct {
	ID      string   `json:"id"`
	Object  string   `json:"object"`
	Created int64    `json:"created"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
}

// Choice represents a choice in the response
type Choice struct {
	Index        int     `json:"index"`
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

// Usage represents token usage information
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// Error represents an API error
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Type    string `json:"type"`
}

// StreamChoice represents a choice in a streaming response
type StreamChoice struct {
	Index        int           `json:"index"`
	Delta        StreamMessage `json:"delta"`
	LogProbs     any           `json:"logprobs"`
	FinishReason *string       `json:"finish_reason"`
}

// StreamMessage represents the delta in a streaming response
type StreamMessage struct {
	Role    string `json:"role,omitempty"`
	Content string `json:"content,omitempty"`
}

// StreamResponse represents a streaming response chunk
type StreamResponse struct {
	ID      string         `json:"id"`
	Object  string         `json:"object"`
	Created int64          `json:"created"`
	Model   string         `json:"model"`
	Choices []StreamChoice `json:"choices"`
}

// ErrorResponse represents an error response from the API
type ErrorResponse struct {
	Error Error `json:"error"`
}

// TextGenerationOptions represents options for text generation
type TextGenerationOptions struct {
	Difficulty    string    `json:"difficulty"`
	Topic         string    `json:"topic"`
	Length        int       `json:"length"`
	Style         string    `json:"style"`
	Purpose       string    `json:"purpose"`
	IncludePunc   bool      `json:"include_punctuation"`
	IncludeNumbers bool     `json:"include_numbers"`
	MaxWords      int       `json:"max_words"`
	MinWords      int       `json:"min_words"`
	Seed          int       `json:"seed,omitempty"`
}

// CachedText represents a cached generated text
type CachedText struct {
	ID          string                 `json:"id"`
	Text        string                 `json:"text"`
	Options     TextGenerationOptions  `json:"options"`
	Model       string                 `json:"model"`
	CreatedAt   time.Time              `json:"created_at"`
	ExpiresAt   time.Time              `json:"expires_at"`
	Usage       Usage                  `json:"usage"`
	Tags        []string               `json:"tags,omitempty"`
}

// CacheConfig represents cache configuration
type CacheConfig struct {
	Enabled bool          `json:"enabled"`
	TTL     time.Duration `json:"ttl"`
	MaxSize int           `json:"max_size"`
}

// LLMConfig represents the configuration for LLM integration
type LLMConfig struct {
	Provider      string         `json:"provider"`
	Model         string         `json:"model"`
	APIKey        string         `json:"api_key"`
	BaseURL       string         `json:"base_url"`
	Timeout       time.Duration  `json:"timeout"`
	MaxTokens     int            `json:"max_tokens"`
	Temperature   float64        `json:"temperature"`
	TopP          float64        `json:"top_p"`
	CacheConfig   CacheConfig    `json:"cache_config"`
	RetryAttempts int            `json:"retry_attempts"`
	RetryDelay    time.Duration  `json:"retry_delay"`
}

// Client interface defines the contract for LLM clients
type Client interface {
	// GenerateText generates text based on the given options
	GenerateText(opts TextGenerationOptions) (string, error)

	// GenerateTextWithModel generates text using a specific model
	GenerateTextWithModel(model string, opts TextGenerationOptions) (string, error)

	// GetModels returns a list of available models
	GetModels() ([]Model, error)

	// GetModel returns a specific model by ID
	GetModel(id string) (*Model, error)

	// HealthCheck checks if the LLM service is available
	HealthCheck() error

	// GetConfig returns the current configuration
	GetConfig() *LLMConfig

	// SetConfig updates the configuration
	SetConfig(config *LLMConfig) error

	// GenerateTextStream generates text with streaming responses
	GenerateTextStream(opts TextGenerationOptions, onChunk func(string) error) (string, error)

	// GenerateTextStreamWithModel generates text using a specific model with streaming
	GenerateTextStreamWithModel(model string, opts TextGenerationOptions, onChunk func(string) error) (string, error)
}

// Generator interface defines the contract for text generators
type Generator interface {
	// GeneratePracticeText generates a typing practice text
	GeneratePracticeText(opts TextGenerationOptions) (*CachedText, error)

	// GenerateTexts generates multiple texts
	GenerateTexts(count int, opts TextGenerationOptions) ([]*CachedText, error)

	// GetRandomText gets a random cached text or generates a new one
	GetRandomText(opts TextGenerationOptions) (*CachedText, error)

	// ClearCache clears the text cache
	ClearCache() error

	// GetCacheStats returns cache statistics
	GetCacheStats() (int, int64, error) // (count, size bytes, error)
}

// Message roles
const (
	RoleSystem    = "system"
	RoleUser      = "user"
	RoleAssistant = "assistant"
)

// Finish reasons
const (
	FinishReasonStop      = "stop"
	FinishReasonLength    = "length"
	FinishReasonContent   = "content_filter"
	FinishReasonFunction  = "function_call"
	FinishReasonToolCalls = "tool_calls"
)

// Error codes
const (
	ErrCodeInvalidRequest     = "invalid_request"
	ErrCodeInvalidAuth        = "invalid_auth"
	ErrCodeRateLimit         = "rate_limit"
	ErrCodeInsufficientQuota = "insufficient_quota"
	ErrCodeModelNotFound      = "model_not_found"
	ErrCodeServerError       = "server_error"
	ErrCodeTimeout           = "timeout"
	ErrCodeNetworkError      = "network_error"
)

// Default configurations
const (
	DefaultMaxTokens     = 500
	DefaultTemperature   = 0.7
	DefaultTopP          = 0.9
	DefaultTimeout       = 30 * time.Second
	DefaultRetryAttempts = 3
	DefaultRetryDelay    = 1 * time.Second
	DefaultCacheTTL      = 24 * time.Hour
	DefaultMaxCacheSize  = 1000
)