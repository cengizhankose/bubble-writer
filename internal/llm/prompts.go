package llm

import (
	"fmt"
	"math/rand"
	"time"
)

// PromptBuilder helps construct prompts for text generation
type PromptBuilder struct {
	rand *rand.Rand
}

// NewPromptBuilder creates a new prompt builder
func NewPromptBuilder() *PromptBuilder {
	return &PromptBuilder{
		rand: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// BuildPrompt constructs a complete prompt based on options
func (pb *PromptBuilder) BuildPrompt(opts TextGenerationOptions) string {
	systemPrompt := pb.buildSystemPrompt(opts)
	userPrompt := pb.buildUserPrompt(opts)

	return fmt.Sprintf("%s\n\n%s", systemPrompt, userPrompt)
}

// buildSystemPrompt creates the system part of the prompt
func (pb *PromptBuilder) buildSystemPrompt(opts TextGenerationOptions) string {
	baseSystem := `You are a helpful AI assistant that creates typing practice texts. Your goal is to generate texts that are:
1. Educational and engaging
2. Appropriate for typing practice
3. Well-formatted and readable
4. Free of offensive or inappropriate content
5. Suitable for the specified difficulty level`

	var difficultyInstructions string
	switch opts.Difficulty {
	case "easy":
		difficultyInstructions = `
For EASY difficulty:
- Use simple vocabulary (common words)
- Keep sentences short and clear
- Use basic punctuation
- Avoid complex terminology
- Target 40-60 words total`
	case "intermediate":
		difficultyInstructions = `
For INTERMEDIATE difficulty:
- Use moderate vocabulary
- Include varied sentence structures
- Use standard punctuation
- Include some professional terms
- Target 60-100 words total`
	case "hard":
		difficultyInstructions = `
For HARD difficulty:
- Use advanced vocabulary
- Include complex sentence structures
- Use sophisticated punctuation
- Include technical and specialized terms
- Target 100-150 words total`
	default:
		difficultyInstructions = `
For GENERAL difficulty:
- Use moderate to advanced vocabulary
- Include varied sentence structures
- Use standard punctuation appropriately
- Target 60-120 words total`
	}

	var styleInstructions string
	switch opts.Style {
	case "technical":
		styleInstructions = `
Focus on TECHNOLOGY topics:
- Software development
- Artificial intelligence
- Cybersecurity
- Programming concepts
- Web development`
	case "literary":
		styleInstructions = `
Focus on LITERARY content:
- Classic literature excerpts
- Poetry and prose
- Literary analysis
- Famous quotes
- Cultural references`
	case "business":
		styleInstructions = `
Focus on BUSINESS topics:
- Entrepreneurship
- Marketing strategies
- Financial concepts
- Business ethics
- Professional development`
	case "educational":
		styleInstructions = `
Focus on EDUCATIONAL content:
- Science facts
- Historical events
- Mathematical concepts
- Geography and culture
- General knowledge`
	case "creative":
		styleInstructions = `
Focus on CREATIVE writing:
- Story prompts
- Creative descriptions
- Imaginative scenarios
- Artistic expressions
- Fictional narratives`
	default:
		styleInstructions = `
Focus on GENERAL INTEREST topics:
- Technology and innovation
- Personal development
- Current events
- Health and wellness
- Career advice`
	}

	return fmt.Sprintf("%s%s%s", baseSystem, difficultyInstructions, styleInstructions)
}

// buildUserPrompt creates the user part of the prompt
func (pb *PromptBuilder) buildUserPrompt(opts TextGenerationOptions) string {
	topicInstruction := ""
	if opts.Topic != "" {
		topicInstruction = fmt.Sprintf("The text should be about: %s\n", opts.Topic)
	}

	purposeInstruction := ""
	switch opts.Purpose {
	case "speed":
		purposeInstruction = "Generate text that helps users improve their typing speed with common letter combinations and words."
	case "accuracy":
		purposeInstruction = "Generate text that helps users improve typing accuracy with varied characters and punctuation."
	case "practice":
		purposeInstruction = "Generate a well-balanced text for general typing practice."
	default:
		purposeInstruction = "Generate a balanced text for general typing practice."
	}

	lengthInstruction := ""
	if opts.MaxWords > 0 || opts.MinWords > 0 {
		if opts.MaxWords > 0 && opts.MinWords > 0 {
			lengthInstruction = fmt.Sprintf("The text should be between %d and %d words.", opts.MinWords, opts.MaxWords)
		} else if opts.MaxWords > 0 {
			lengthInstruction = fmt.Sprintf("The text should be approximately %d words or less.", opts.MaxWords)
		} else if opts.MinWords > 0 {
			lengthInstruction = fmt.Sprintf("The text should be at least %d words.", opts.MinWords)
		}
	} else {
		lengthInstruction = "The text should be approximately 80-100 words."
	}

	punctuationInstruction := ""
	if opts.IncludePunc {
		punctuationInstruction = "Include a variety of punctuation marks (periods, commas, question marks, etc.)."
	} else {
		punctuationInstruction = "Use only basic punctuation (periods at the end of sentences)."
	}

	numberInstruction := ""
	if opts.IncludeNumbers {
		numberInstruction = "Include some numbers in the text."
	} else {
		numberInstruction = "Avoid using numbers in the text."
	}

	userPrompt := fmt.Sprintf(`%s

%s

%s

%s

%s

%s

Please generate a typing practice text that meets all these criteria. Return only the text itself, without any additional commentary or explanations.`,
		topicInstruction,
		purposeInstruction,
		lengthInstruction,
		punctuationInstruction,
		numberInstruction)

	return userPrompt
}

// GenerateRandomPrompt creates a random prompt with varied parameters
func (pb *PromptBuilder) GenerateRandomPrompt() TextGenerationOptions {
	difficulties := []string{"easy", "intermediate", "hard"}
	styles := []string{"technical", "literary", "business", "educational", "creative", "general"}
	purposes := []string{"speed", "accuracy", "practice"}
	topics := []string{
		"artificial intelligence and machine learning",
		"climate change and environmental sustainability",
		"remote work and digital nomad lifestyle",
		"space exploration and scientific discoveries",
		"social media and digital communication",
		"healthy eating and lifestyle choices",
		"financial literacy and investment strategies",
		"creative writing and storytelling",
		"cybersecurity and online privacy",
		"continuous learning and personal growth",
	}

	return TextGenerationOptions{
		Difficulty:     difficulties[pb.rand.Intn(len(difficulties))],
		Topic:         topics[pb.rand.Intn(len(topics))],
		Length:        0, // Will be determined by difficulty
		Style:         styles[pb.rand.Intn(len(styles))],
		Purpose:       purposes[pb.rand.Intn(len(purposes))],
		IncludePunc:   true,
		IncludeNumbers: pb.rand.Float32() > 0.7, // 30% chance to include numbers
		MaxWords:      pb.rand.Intn(50) + 50,   // 50-100 words
		MinWords:      30,
	}
}

// ValidateOptions validates text generation options
func (pb *PromptBuilder) ValidateOptions(opts *TextGenerationOptions) error {
	if opts.Difficulty == "" {
		opts.Difficulty = "intermediate"
	}
	if opts.Style == "" {
		opts.Style = "general"
	}
	if opts.Purpose == "" {
		opts.Purpose = "practice"
	}
	if opts.MaxWords == 0 {
		switch opts.Difficulty {
		case "easy":
			opts.MaxWords = 60
		case "intermediate":
			opts.MaxWords = 100
		case "hard":
			opts.MaxWords = 150
		default:
			opts.MaxWords = 100
		}
	}
	if opts.MinWords == 0 {
		opts.MinWords = opts.MaxWords / 2
	}
	if opts.MinWords > opts.MaxWords {
		opts.MinWords = opts.MaxWords
	}
	if opts.MaxWords < 10 {
		opts.MaxWords = 10
	}
	if opts.MinWords < 5 {
		opts.MinWords = 5
	}

	return nil
}

// GetPromptSuggestions returns example prompts for different scenarios
func (pb *PromptBuilder) GetPromptSuggestions() map[string][]TextGenerationOptions {
	suggestions := make(map[string][]TextGenerationOptions)

	// Easy level suggestions
	suggestions["easy"] = []TextGenerationOptions{
		{
			Difficulty:     "easy",
			Topic:         "daily routines and simple activities",
			Style:         "general",
			Purpose:       "practice",
			IncludePunc:   true,
			IncludeNumbers: false,
			MaxWords:      50,
			MinWords:      30,
		},
		{
			Difficulty:     "easy",
			Topic:         "family and friends",
			Style:         "general",
			Purpose:       "accuracy",
			IncludePunc:   false,
			IncludeNumbers: false,
			MaxWords:      40,
			MinWords:      25,
		},
	}

	// Intermediate level suggestions
	suggestions["intermediate"] = []TextGenerationOptions{
		{
			Difficulty:     "intermediate",
			Topic:         "technology and innovation",
			Style:         "technical",
			Purpose:       "speed",
			IncludePunc:   true,
			IncludeNumbers: true,
			MaxWords:      80,
			MinWords:      60,
		},
		{
			Difficulty:     "intermediate",
			Topic:         "business and entrepreneurship",
			Style:         "business",
			Purpose:       "practice",
			IncludePunc:   true,
			IncludeNumbers: false,
			MaxWords:      100,
			MinWords:      70,
		},
	}

	// Hard level suggestions
	suggestions["hard"] = []TextGenerationOptions{
		{
			Difficulty:     "hard",
			Topic:         "artificial intelligence and ethics",
			Style:         "technical",
			Purpose:       "accuracy",
			IncludePunc:   true,
			IncludeNumbers: true,
			MaxWords:      150,
			MinWords:      100,
		},
		{
			Difficulty:     "hard",
			Topic:         "quantum computing and physics",
			Style:         "technical",
			Purpose:       "speed",
			IncludePunc:   true,
			IncludeNumbers: true,
			MaxWords:      120,
			MinWords:      80,
		},
	}

	// Style-specific suggestions
	suggestions["styles"] = []TextGenerationOptions{
		{
			Difficulty:     "intermediate",
			Topic:         "software development best practices",
			Style:         "technical",
			Purpose:       "practice",
			IncludePunc:   true,
			IncludeNumbers: true,
			MaxWords:      90,
			MinWords:      60,
		},
		{
			Difficulty:     "intermediate",
			Topic:         "classical literature analysis",
			Style:         "literary",
			Purpose:       "accuracy",
			IncludePunc:   true,
			IncludeNumbers: false,
			MaxWords:      100,
			MinWords:      70,
		},
		{
			Difficulty:     "intermediate",
			Topic:         "startup funding strategies",
			Style:         "business",
			Purpose:       "speed",
			IncludePunc:   true,
			IncludeNumbers: true,
			MaxWords:      85,
			MinWords:      55,
		},
	}

	return suggestions
}

// FormatPromptForDisplay formats the prompt for logging/debugging
func (pb *PromptBuilder) FormatPromptForDisplay(opts TextGenerationOptions) string {
	return fmt.Sprintf("Prompt Options:\n"+
		"  Difficulty: %s\n"+
		"  Topic: %s\n"+
		"  Style: %s\n"+
		"  Purpose: %s\n"+
		"  Max Words: %d\n"+
		"  Min Words: %d\n"+
		"  Include Punctuation: %t\n"+
		"  Include Numbers: %t\n",
		opts.Difficulty,
		opts.Topic,
		opts.Style,
		opts.Purpose,
		opts.MaxWords,
		opts.MinWords,
		opts.IncludePunc,
		opts.IncludeNumbers)
}