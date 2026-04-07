package app

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/cengizhankose/bubble-writer/internal/analytics"
	"github.com/cengizhankose/bubble-writer/internal/config"
	"github.com/cengizhankose/bubble-writer/internal/game"
	"github.com/cengizhankose/bubble-writer/internal/llm"
	"github.com/cengizhankose/bubble-writer/internal/ui"
	tea "github.com/charmbracelet/bubbletea"
)

// App represents the main application
type App struct {
	// Configuration
	config *config.Config

	// Game model
	model game.Model

	// UI components
	renderer *ui.Renderer

	// Text provider
	textProvider *game.TextProvider

	// LLM service
	llmGenerator *llm.TextGenerator
	llmEnabled   bool

	// Analytics
	analyticsStore *analytics.Store

	// Application state
	initialized      bool
	isGeneratingText bool
	isStreamingText bool
	streamingText   strings.Builder
	lastError       string
}

// NewApp creates a new application instance
func NewApp(config *config.Config) *App {
	// Initialize text provider
	textProvider := game.NewTextProvider()

	// Initialize LLM service if enabled
	var llmGen *llm.TextGenerator
	llmEnabled := false

	if config.LLM.Provider != "" && config.GetAPIKey() != "" {
		llmConfig := &llm.LLMConfig{
			Provider:      config.LLM.Provider,
			Model:         config.LLM.Model,
			APIKey:        config.GetAPIKey(),
			BaseURL:       config.LLM.BaseURL,
			Timeout:       config.LLM.Timeout,
			MaxTokens:     config.LLM.MaxTokens,
			Temperature:   config.LLM.Temperature,
			TopP:          config.LLM.TopP,
			CacheConfig:   llm.CacheConfig{
				Enabled: config.LLM.CacheEnabled,
				TTL:     config.LLM.CacheTTL,
				MaxSize: config.Game.MaxTextLength, // Use same limit as game
			},
			RetryAttempts: 3,
			RetryDelay:    time.Second,
		}

		// Create OpenRouter client
		llmClient := llm.NewOpenRouterClient(llmConfig)

		// Create text generator with cache in data directory
		dbPath := filepath.Join(config.Paths.DataDir, "texts.db")
		llmGen = llm.NewTextGenerator(llmClient, dbPath)
		llmEnabled = true

		// Health check (non-blocking, failure is non-fatal)
		_ = llmClient.HealthCheck()
	}

	// Get initial text - try LLM first if enabled, then fall back to static texts
	var initialText string
	if llmEnabled {
		if cachedText, err := llmGen.GetRandomText(llmGen.GenerateRandomPrompt()); err == nil {
			initialText = cachedText.Text
			textProvider.AddText(initialText) // Add to static provider for fallback
		}
	}

	if initialText == "" {
		initialText = textProvider.GetRandomText()
	}

	// Create game model
	gameModel := game.NewModel(initialText)

	// Create renderer
	renderer := ui.NewRenderer(config.UI.Theme)

	// Initialize analytics store
	analyticsDBPath := filepath.Join(config.Paths.DataDir, "analytics.db")
	analyticsStore, _ := analytics.NewStore(analyticsDBPath)

	// Create app
	app := &App{
		config:         config,
		model:          gameModel,
		renderer:       renderer,
		textProvider:   textProvider,
		llmGenerator:   llmGen,
		llmEnabled:     llmEnabled,
		analyticsStore: analyticsStore,
		initialized:    true,
	}

	return app
}

// Init initializes the application
func (a *App) Init() tea.Cmd {
	if !a.initialized {
		return func() tea.Msg {
			return ErrorMsg{Error: fmt.Errorf("application not properly initialized")}
		}
	}

	// Set up periodic tick for real-time updates
	return a.tickCmd()
}

// Update handles incoming messages
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return a.handleKeyMsg(msg)

	case TickMsg:
		return a.handleTickMsg(msg)

	case ThemeChangeMsg:
		return a.handleThemeChangeMsg(msg)

	case GameResetMsg:
		return a.handleGameResetMsg(msg)

	case TextGeneratedMsg:
		return a.handleTextGeneratedMsg(msg)

	case GenerateAITextMsg:
		return a.handleGenerateAITextMsg()

	case TextStreamStartMsg:
		return a.handleTextStreamStartMsg(msg)

	case TextStreamChunkMsg:
		return a.handleTextStreamChunkMsg(msg)

	case TextStreamEndMsg:
		return a.handleTextStreamEndMsg(msg)

	case ErrorMsg:
		return a.handleErrorMsg(msg)

	case QuitMsg:
		return a, tea.Quit

	case tea.WindowSizeMsg:
		a.model.SetDimensions(msg.Width, msg.Height)
		a.renderer.SetDimensions(msg.Width, msg.Height)
		return a, nil
	}

	return a, nil
}

// View renders the application UI
func (a *App) View() string {
	if !a.initialized {
		return "Error: Application not properly initialized"
	}

	return a.renderer.RenderWithError(a.model, a.llmEnabled, a.isGeneratingText, a.lastError)
}

// handleKeyMsg handles keyboard input
func (a *App) handleKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch a.model.State {
	case game.ReadyState:
		return a.handleReadyStateKeyMsg(msg)
	case game.TypingState:
		return a.handleTypingStateKeyMsg(msg)
	case game.FinishedState:
		return a.handleFinishedStateKeyMsg(msg)
	}
	return a, nil
}

// handleReadyStateKeyMsg handles key messages in the ready state
func (a *App) handleReadyStateKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEnter, tea.KeySpace:
		a.model.Start()
		return a, a.tickCmd()
	case tea.KeyCtrlC, tea.KeyEsc:
		return a, tea.Quit
	}

	// Check for single character keys
	if msg.String() == "a" {
		// Generate AI text if LLM is enabled
		if a.IsLLMEnabled() {
			return a, func() tea.Msg { return GenerateAITextMsg{} }
		}
	}
	return a, nil
}

// handleTypingStateKeyMsg handles key messages in the typing state
func (a *App) handleTypingStateKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC, tea.KeyEsc:
		return a, tea.Quit
	case tea.KeyBackspace:
		a.model.Backspace()
		return a, a.tickCmd()
	}

	// Handle character input
	if len(msg.String()) == 1 {
		a.model.TypeChar(msg.String())

		// If the game just finished, persist the session analytics
		if a.model.State == game.FinishedState {
			a.saveSessionAnalytics()
		}

		return a, a.tickCmd()
	}

	return a, nil
}

// handleFinishedStateKeyMsg handles key messages in the finished state
func (a *App) handleFinishedStateKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter", "r":
		// Reset with same text
		a.model.Reset(a.model.Text)
		return a, a.tickCmd()
	case "n":
		// Generate new text via LLM if available, otherwise use static
		if a.IsLLMEnabled() {
			a.isGeneratingText = true
			return a, a.GenerateRandomLLMText()
		}
		newText := a.textProvider.GetRandomText()
		a.model.Reset(newText)
		return a, a.tickCmd()
	case "ctrl+c", "esc":
		return a, tea.Quit
	}
	return a, nil
}

// handleTickMsg handles periodic tick messages
func (a *App) handleTickMsg(msg TickMsg) (tea.Model, tea.Cmd) {
	if a.model.State == game.TypingState {
		a.model.UpdateRealTimeStats()
		return a, a.tickCmd()
	}
	return a, nil
}

// handleThemeChangeMsg handles theme change messages
func (a *App) handleThemeChangeMsg(msg ThemeChangeMsg) (tea.Model, tea.Cmd) {
	if a.renderer.SetTheme(msg.Theme) {
		// Save theme to config
		a.config.UI.Theme = msg.Theme
	}
	return a, nil
}

// handleGenerateAITextMsg handles AI text generation requests
func (a *App) handleGenerateAITextMsg() (tea.Model, tea.Cmd) {
	a.isGeneratingText = true
	a.lastError = "" // Clear any previous error
	return a, a.GenerateRandomLLMText()
}

// handleGameResetMsg handles game reset messages
func (a *App) handleGameResetMsg(msg GameResetMsg) (tea.Model, tea.Cmd) {
	var newText string
	if msg.NewText {
		newText = a.textProvider.GetRandomText()
	} else {
		newText = a.model.Text
	}

	a.model.Reset(newText)
	return a, a.tickCmd()
}

// handleTextGeneratedMsg handles text generation messages
func (a *App) handleTextGeneratedMsg(msg TextGeneratedMsg) (tea.Model, tea.Cmd) {
	a.isGeneratingText = false // Reset generation flag

	if msg.Err != nil {
		return a, func() tea.Msg {
			return ErrorMsg{Error: fmt.Errorf("failed to generate text: %w", msg.Err)}
		}
	}

	if msg.Text != "" {
		a.textProvider.AddText(msg.Text)
		// Reset the model with the new AI-generated text
		a.model.Reset(msg.Text)
		a.lastError = "" // Clear any previous error on success
	}

	// Force immediate screen refresh to clear "Generating..." message
	return a, a.tickCmd()
}

// handleTextStreamStartMsg handles the start of text streaming
func (a *App) handleTextStreamStartMsg(msg TextStreamStartMsg) (tea.Model, tea.Cmd) {
	a.isStreamingText = true
	a.streamingText.Reset()
	return a, nil
}

// handleTextStreamChunkMsg handles incoming text chunks during streaming
func (a *App) handleTextStreamChunkMsg(msg TextStreamChunkMsg) (tea.Model, tea.Cmd) {
	if a.isStreamingText {
		a.streamingText.WriteString(msg.Text)
		// Update the model with the current streaming text
		a.model.Reset(a.streamingText.String())
	}
	return a, a.tickCmd() // Force UI refresh to show new text
}

// handleTextStreamEndMsg handles the end of text streaming
func (a *App) handleTextStreamEndMsg(msg TextStreamEndMsg) (tea.Model, tea.Cmd) {
	a.isStreamingText = false
	a.isGeneratingText = false

	if msg.Err != nil {
		// Handle streaming error
		return a, func() tea.Msg {
			return ErrorMsg{Error: fmt.Errorf("streaming failed: %w", msg.Err)}
		}
	}

	if msg.Text != "" {
		a.textProvider.AddText(msg.Text)
		// Reset the model with the complete text
		a.model.Reset(msg.Text)
	}

	return a, a.tickCmd() // Force UI refresh
}

// handleErrorMsg handles error messages
func (a *App) handleErrorMsg(msg ErrorMsg) (tea.Model, tea.Cmd) {
	// Reset generation state on error
	a.isGeneratingText = false
	a.isStreamingText = false
	a.streamingText.Reset()

	// Set error for display
	a.lastError = msg.Error.Error()

	return a, a.tickCmd() // Force UI refresh to show error
}

// tickCmd creates a command that sends tick messages periodically
func (a *App) tickCmd() tea.Cmd {
	interval := time.Duration(a.config.UI.RefreshRate) * time.Millisecond
	return tea.Tick(interval, func(t time.Time) tea.Msg {
		return TickMsg{Time: t}
	})
}

// saveSessionAnalytics persists the completed session to the analytics store.
func (a *App) saveSessionAnalytics() {
	if a.analyticsStore == nil {
		return
	}

	result := analytics.SessionResult{
		Text:            a.model.Text,
		StartedAt:       a.model.SessionLog.StartedAt,
		FinishedAt:      a.model.SessionLog.FinishedAt,
		WPM:             a.model.Stats.GetWPM(),
		Accuracy:        a.model.Stats.GetAccuracy(),
		TotalChars:      a.model.Stats.TotalChars,
		CorrectChars:    a.model.Stats.CorrectChars,
		IncorrectChars:  a.model.Stats.IncorrectChars,
		CorrectedErrors: a.model.Stats.CorrectedErrors,
		DurationSec:     a.model.Timer.ElapsedSeconds(),
	}

	// Save in a goroutine so it doesn't block the UI
	go a.analyticsStore.SaveSession(result, a.model.SessionLog)
}

// GetAnalyticsStore returns the analytics store (may be nil).
func (a *App) GetAnalyticsStore() *analytics.Store {
	return a.analyticsStore
}

// GetConfig returns the current configuration
func (a *App) GetConfig() *config.Config {
	return a.config
}

// GetModel returns the current game model
func (a *App) GetModel() game.Model {
	return a.model
}

// GetRenderer returns the UI renderer
func (a *App) GetRenderer() *ui.Renderer {
	return a.renderer
}

// GetTextProvider returns the text provider
func (a *App) GetTextProvider() *game.TextProvider {
	return a.textProvider
}

// IsInitialized returns true if the application is properly initialized
func (a *App) IsInitialized() bool {
	return a.initialized
}

// GetAvailableThemes returns a list of available themes
func (a *App) GetAvailableThemes() []string {
	return a.renderer.GetAvailableThemes()
}

// GetCurrentTheme returns the current theme name
func (a *App) GetCurrentTheme() string {
	return a.renderer.GetThemeName()
}

// SetTheme changes the current theme
func (a *App) SetTheme(themeName string) bool {
	return a.renderer.SetTheme(themeName)
}

// ResetGame resets the game with optionally a new text
func (a *App) ResetGame(newText bool) tea.Cmd {
	return func() tea.Msg {
		return GameResetMsg{NewText: newText}
	}
}

// GenerateText generates a new text using LLM or falls back to static texts
func (a *App) GenerateText() tea.Cmd {
	return func() tea.Msg {
		if a.llmEnabled && a.llmGenerator != nil {
			// Generate random options for variety
			opts := a.llmGenerator.GenerateRandomPrompt()

			// Try to generate a new text
			if cachedText, err := a.llmGenerator.GeneratePracticeText(opts); err == nil {
				// Add to static provider for future fallback
				a.textProvider.AddText(cachedText.Text)
				return TextGeneratedMsg{Text: cachedText.Text}
			}
		}

		// Fallback to static text
		fallbackText := a.textProvider.GetRandomText()
		return TextGeneratedMsg{Text: fallbackText}
	}
}

// GenerateTextWithOptions generates a text with specific options
func (a *App) GenerateTextWithOptions(opts llm.TextGenerationOptions) tea.Cmd {
	return func() tea.Msg {
		if a.llmEnabled && a.llmGenerator != nil {
			// Send stream start message
			return a.GenerateTextStream(opts)
		}

		// Fallback to static text
		fallbackText := a.textProvider.GetRandomText()
		return TextGeneratedMsg{Text: fallbackText}
	}
}

// GenerateTextStream generates text with streaming responses
func (a *App) GenerateTextStream(opts llm.TextGenerationOptions) tea.Msg {
	// For now, use the existing non-streaming method with screen refresh fix
	if a.llmGenerator != nil {
		if cachedText, err := a.llmGenerator.GeneratePracticeText(opts); err == nil {
			a.textProvider.AddText(cachedText.Text)
			return TextGeneratedMsg{Text: cachedText.Text}
		}
	}

	// Fallback to static text
	fallbackText := a.textProvider.GetRandomText()
	return TextGeneratedMsg{Text: fallbackText}
}

// IsLLMEnabled returns true if LLM integration is enabled and available
func (a *App) IsLLMEnabled() bool {
	return a.llmEnabled && a.llmGenerator != nil
}

// GetLLMStats returns LLM cache statistics
func (a *App) GetLLMStats() (int, int64, error) {
	if !a.IsLLMEnabled() {
		return 0, 0, fmt.Errorf("LLM not enabled")
	}
	return a.llmGenerator.GetCacheStats()
}

// ClearLLMCache clears the LLM text cache
func (a *App) ClearLLMCache() error {
	if !a.IsLLMEnabled() {
		return fmt.Errorf("LLM not enabled")
	}
	return a.llmGenerator.ClearCache()
}

// GetLLMPromptSuggestions returns prompt suggestions
func (a *App) GetLLMPromptSuggestions() map[string][]llm.TextGenerationOptions {
	if !a.IsLLMEnabled() {
		return make(map[string][]llm.TextGenerationOptions)
	}
	return a.llmGenerator.GetPromptSuggestions()
}

// GenerateRandomLLMText generates a text with random options
func (a *App) GenerateRandomLLMText() tea.Cmd {
	return func() tea.Msg {
		if !a.IsLLMEnabled() {
			return TextGeneratedMsg{
				Text: "",
				Err:  fmt.Errorf("LLM not enabled"),
			}
		}

		opts := a.llmGenerator.GenerateRandomPrompt()
		// Call GenerateTextStream directly (returns tea.Msg) instead of
		// GenerateTextWithOptions (returns tea.Cmd) to avoid nested Cmd
		return a.GenerateTextStream(opts)
	}
}

// Quit quits the application
func (a *App) Quit() tea.Cmd {
	return func() tea.Msg {
		return QuitMsg{}
	}
}