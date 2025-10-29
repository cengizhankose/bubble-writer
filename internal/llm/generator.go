package llm

import (
	"fmt"
	"sync"
	"time"
	_ "github.com/mattn/go-sqlite3"
)

// isWhitespace checks if a rune is whitespace
func isWhitespace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r'
}

// TextGenerator implements Generator interface
type TextGenerator struct {
	client       Client
	cache        *TextCache
	promptBuilder *PromptBuilder
	mu           sync.RWMutex
	cachedTexts   []string
}

// NewTextGenerator creates a new text generator
func NewTextGenerator(client Client) *TextGenerator {
	gen := &TextGenerator{
		client:       client,
		promptBuilder: NewPromptBuilder(),
	}

	// Initialize cache
	cache, err := NewTextCache("texts.db")
	if err == nil {
		gen.cache = cache
		// Load cached text IDs
		gen.cachedTexts = cache.GetTextIDs()
	}

	return gen
}

// GeneratePracticeText generates a typing practice text
func (g *TextGenerator) GeneratePracticeText(opts TextGenerationOptions) (*CachedText, error) {
	// Validate options
	if err := g.promptBuilder.ValidateOptions(&opts); err != nil {
		return nil, fmt.Errorf("invalid options: %w", err)
	}

	// Check cache first
	if g.cache != nil {
		if cachedText := g.cache.GetByOptions(opts); cachedText != nil {
			return cachedText, nil
		}
	}

	// Generate new text
	text, err := g.client.GenerateText(opts)
	if err != nil {
		return nil, fmt.Errorf("failed to generate text: %w", err)
	}

	// Clean and validate generated text
	cleanedText := g.validateAndCleanText(text, opts)
	if cleanedText == "" {
		return nil, fmt.Errorf("generated text was invalid or empty")
	}

	// Create cached text
	cachedText := &CachedText{
		ID:        g.generateID(opts),
		Text:      cleanedText,
		Options:   opts,
		Model:      g.client.GetConfig().Model,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(g.client.GetConfig().CacheConfig.TTL),
		Tags:       g.generateTags(opts),
	}

	// Cache the text
	if g.cache != nil {
		if err := g.cache.Put(cachedText); err != nil {
			// Log warning but don't fail
			fmt.Printf("Warning: failed to cache text: %v\n", err)
		} else {
			g.addCachedTextID(cachedText.ID)
		}
	}

	return cachedText, nil
}

// GenerateTexts generates multiple texts
func (g *TextGenerator) GenerateTexts(count int, opts TextGenerationOptions) ([]*CachedText, error) {
	if count <= 0 {
		return nil, fmt.Errorf("count must be positive")
	}

	texts := make([]*CachedText, 0, count)

	for i := 0; i < count; i++ {
		// Add some variation for each text
		if i > 0 {
			// Vary options slightly for each text
			optsCopy := opts
			optsCopy.Seed = time.Now().Nanosecond() % 1000000 // Use current time as seed
			opts = optsCopy
		}

		text, err := g.GeneratePracticeText(opts)
		if err != nil {
			// If one text fails, continue with others
			fmt.Printf("Warning: failed to generate text %d: %v\n", i+1, err)
			continue
		}

		texts = append(texts, text)
	}

	if len(texts) == 0 {
		return nil, fmt.Errorf("failed to generate any texts")
	}

	return texts, nil
}

// GetRandomText gets a random cached text or generates a new one
func (g *TextGenerator) GetRandomText(opts TextGenerationOptions) (*CachedText, error) {
	// Try to get a random cached text first
	if g.cache != nil {
		if cachedText := g.cache.GetRandom(); cachedText != nil {
			return cachedText, nil
		}
	}

	// Generate a new text with random options
	randomOpts := g.promptBuilder.GenerateRandomPrompt()
	return g.GeneratePracticeText(randomOpts)
}

// ClearCache clears all cached texts
func (g *TextGenerator) ClearCache() error {
	if g.cache == nil {
		return fmt.Errorf("cache is not enabled")
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	if err := g.cache.Clear(); err != nil {
		return fmt.Errorf("failed to clear cache: %w", err)
	}

	g.cachedTexts = nil
	return nil
}

// GetCacheStats returns cache statistics
func (g *TextGenerator) GetCacheStats() (int, int64, error) {
	if g.cache == nil {
		return 0, 0, nil // No cache enabled
	}

	count, size, err := g.cache.Stats()
	if err != nil {
		return 0, 0, fmt.Errorf("failed to get cache stats: %w", err)
	}

	return count, size, nil
}

// GetCachedTexts returns all cached texts
func (g *TextGenerator) GetCachedTexts() ([]*CachedText, error) {
	if g.cache == nil {
		return nil, nil // No cache enabled
	}

	texts, err := g.cache.GetAll()
	return texts, err
}

// RemoveCachedText removes a text from cache
func (g *TextGenerator) RemoveCachedText(id string) error {
	if g.cache == nil {
		return nil // No cache enabled
	}

	if err := g.cache.Delete(id); err != nil {
		return fmt.Errorf("failed to remove cached text: %w", err)
	}

	g.removeCachedTextID(id)
	return nil
}

// generateID generates a unique ID for a cached text
func (g *TextGenerator) generateID(opts TextGenerationOptions) string {
	data := fmt.Sprintf("%s-%s-%d-%t",
		opts.Difficulty,
		opts.Topic,
		opts.MaxWords,
		time.Now().UnixNano(),
	)
	// Simple hash - in production, use a better hash function
	return fmt.Sprintf("txt_%x", data)
}

// generateTags generates tags for a cached text
func (g *TextGenerator) generateTags(opts TextGenerationOptions) []string {
	tags := []string{
		"generated",
		opts.Difficulty,
		opts.Style,
		opts.Purpose,
	}

	if opts.Topic != "" {
		tags = append(tags, "topic_"+opts.Topic)
	}

	if opts.IncludePunc {
		tags = append(tags, "with_punctuation")
	}

	if opts.IncludeNumbers {
		tags = append(tags, "with_numbers")
	}

	return tags
}

// validateAndCleanText validates and cleans generated text
func (g *TextGenerator) validateAndCleanText(text string, opts TextGenerationOptions) string {
	// Basic validation
	if text == "" {
		return ""
	}

	// Remove excessive whitespace
	text = g.cleanWhitespace(text)

	// Check minimum length
	if len(text) < 50 { // Minimum reasonable length
		return ""
	}

	// Check if text is mostly gibberish (basic check)
	if !g.isReasonableText(text) {
		return ""
	}

	// Ensure text ends with proper punctuation if requested
	if opts.IncludePunc && !g.hasProperEnding(text) {
		text = g.addProperEnding(text)
	}

	return text
}

// cleanWhitespace removes excessive whitespace from text
func (g *TextGenerator) cleanWhitespace(text string) string {
	// Remove leading/trailing whitespace
	text = trimString(text)

	// Replace multiple spaces with single spaces
	text = collapseSpaces(text)

	// Replace multiple newlines with single newlines
	text = collapseNewlines(text)

	return text
}

// trimString removes leading/trailing whitespace
func trimString(s string) string {
	return trimRight(trimLeft(s))
}

// trimLeft removes leading whitespace
func trimLeft(s string) string {
	for len(s) > 0 && isWhitespace(rune(s[0])) {
		s = s[1:]
	}
	return s
}

// trimRight removes trailing whitespace
func trimRight(s string) string {
	for len(s) > 0 && isWhitespace(rune(s[len(s)-1])) {
		s = s[:len(s)-1]
	}
	return s
}

// collapseSpaces replaces multiple spaces with single spaces
func collapseSpaces(s string) string {
	result := make([]rune, 0, len(s))
	lastWasSpace := false

	for _, r := range s {
		if isWhitespace(r) {
			if !lastWasSpace {
				result = append(result, ' ')
			}
			lastWasSpace = true
		} else {
			result = append(result, r)
			lastWasSpace = false
		}
	}

	return string(result)
}

// collapseNewlines replaces multiple newlines with single newlines
func collapseNewlines(s string) string {
	result := make([]rune, 0, len(s))
	lastWasNewline := false

	for _, r := range s {
		if r == '\n' {
			if !lastWasNewline {
				result = append(result, '\n')
			}
			lastWasNewline = true
		} else {
			result = append(result, r)
			lastWasNewline = false
		}
	}

	return string(result)
}


// isReasonableText does a basic check if text is reasonable
func (g *TextGenerator) isReasonableText(text string) bool {
	if len(text) < 50 {
		return false
	}

	// Check for reasonable word count
	words := splitWords(text)
	if len(words) < 10 { // At least 10 words
		return false
	}

	// Check for average word length
	totalChars := 0
	for _, word := range words {
		totalChars += len(word)
	}
	if totalChars/len(words) < 2 || totalChars/len(words) > 15 {
		return false
	}

	// Check for reasonable punctuation
	puncCount := 0
	for _, r := range text {
		if isPunctuation(r) {
			puncCount++
		}
	}
	if float64(puncCount)/float64(len(text)) > 0.2 { // More than 20% punctuation
		return false
	}

	return true
}

// hasProperEnding checks if text ends with proper punctuation
func (g *TextGenerator) hasProperEnding(text string) bool {
	text = trimRight(text)
	if len(text) == 0 {
		return false
	}

	lastChar := text[len(text)-1]
	return lastChar == '.' || lastChar == '!' || lastChar == '?' || lastChar == ';'
}

// addProperEnding adds proper punctuation to text
func (g *TextGenerator) addProperEnding(text string) string {
	text = trimRight(text)
	if len(text) == 0 {
		return "."
	}

	// Add period if no ending punctuation
	return text + "."
}

// splitWords splits text into words
func splitWords(text string) []string {
	words := make([]string, 0)
	current := ""

	for _, r := range text {
		if isWhitespace(r) {
			if current != "" {
				words = append(words, current)
				current = ""
			}
		} else {
			current += string(r)
		}
	}

	if current != "" {
		words = append(words, current)
	}

	return words
}

// isPunctuation checks if a rune is punctuation
func isPunctuation(r rune) bool {
	return r == '.' || r == ',' || r == '!' || r == '?' ||
		   r == ';' || r == ':' || r == '"' || r == '\'' ||
		   r == '(' || r == ')' || r == '[' || r == ']' ||
		   r == '{' || r == '}'
}

// addCachedTextID adds a text ID to the cached list
func (g *TextGenerator) addCachedTextID(id string) {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.cachedTexts = append(g.cachedTexts, id)
}

// removeCachedTextID removes a text ID from the cached list
func (g *TextGenerator) removeCachedTextID(id string) {
	g.mu.Lock()
	defer g.mu.Unlock()

	for i, cachedID := range g.cachedTexts {
		if cachedID == id {
			g.cachedTexts = append(g.cachedTexts[:i], g.cachedTexts[i+1:]...)
			return
		}
	}
}

// GetPromptSuggestions returns prompt suggestions for different scenarios
func (g *TextGenerator) GetPromptSuggestions() map[string][]TextGenerationOptions {
	return g.promptBuilder.GetPromptSuggestions()
}

// FormatPromptForDisplay formats a prompt for display
func (g *TextGenerator) FormatPromptForDisplay(opts TextGenerationOptions) string {
	return g.promptBuilder.FormatPromptForDisplay(opts)
}

// GenerateRandomPrompt generates random options for text generation
func (g *TextGenerator) GenerateRandomPrompt() TextGenerationOptions {
	return g.promptBuilder.GenerateRandomPrompt()
}