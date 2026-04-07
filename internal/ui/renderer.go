package ui

import (
	"strings"

	"github.com/cengizhankose/bubble-writer/internal/game"
	"github.com/cengizhankose/bubble-writer/internal/ui/components"
	"github.com/cengizhankose/bubble-writer/internal/styles"
)

// Renderer orchestrates all UI components
type Renderer struct {
	themeName    string
	styles       styles.TextStyles
	textDisplay  *components.TextDisplay
	statsDisplay *components.StatsDisplay
	progressBar  *components.ProgressBar
	errorBanner  *components.ErrorBanner
	width        int
	height       int
}

// NewRenderer creates a new renderer with the given theme
func NewRenderer(themeName string) *Renderer {
	themeStyles := styles.GetStyles(themeName)

	return &Renderer{
		themeName:    themeName,
		styles:       themeStyles,
		textDisplay:  components.NewTextDisplay(themeStyles),
		statsDisplay: components.NewStatsDisplay(themeStyles),
		progressBar:  components.NewProgressBar(&themeStyles.Progress, 30),
		errorBanner:  components.NewErrorBanner(themeStyles),
		width:        80,
		height:       24,
	}
}

// Render renders the complete UI for the given model
func (r *Renderer) Render(model game.Model) string {
	return r.RenderWithLLMStatus(model, false, false)
}

// RenderWithLLMStatus renders the complete UI with LLM status information
func (r *Renderer) RenderWithLLMStatus(model game.Model, llmEnabled bool, isGeneratingText bool) string {
	return r.RenderWithError(model, llmEnabled, isGeneratingText, "")
}

// RenderWithError renders the complete UI with error information
func (r *Renderer) RenderWithError(model game.Model, llmEnabled bool, isGeneratingText bool, errorMessage string) string {
	var sb strings.Builder

	// Render title
	sb.WriteString(r.renderTitle())

	// Render error banner if there's an error
	if errorMessage != "" {
		r.errorBanner.SetError(errorMessage)
		sb.WriteString("\n")
		sb.WriteString(r.errorBanner.Render())
		sb.WriteString("\n")
	} else {
		r.errorBanner.Clear()
	}

	// Render content based on state
	switch model.State {
	case game.ReadyState:
		sb.WriteString(r.renderReadyState(model, llmEnabled, isGeneratingText))
	case game.TypingState:
		sb.WriteString(r.renderTypingState(model))
	case game.FinishedState:
		sb.WriteString(r.renderFinishedState(model))
	}

	return sb.String()
}

// renderTitle renders the application title with current mode
func (r *Renderer) renderTitle() string {
	return r.styles.Title.Render("⌨️  Bubble Writer - Typing Practice")
}

// renderReadyState renders the UI for the ready state
func (r *Renderer) renderReadyState(model game.Model, llmEnabled bool, isGeneratingText bool) string {
	var sb strings.Builder

	sb.WriteString("\n\n")
	sb.WriteString(r.textDisplay.Render(model))
	sb.WriteString("\n\n")

	// Build help text based on LLM status
	helpText := "Press ENTER or SPACE to start typing"
	if llmEnabled {
		if isGeneratingText {
			helpText = "Generating AI text... Please wait"
		} else {
			helpText = "Press ENTER or SPACE to start typing • (A) Generate AI Text"
		}
	}

	sb.WriteString(r.renderHelpText(helpText))

	return sb.String()
}

// renderTypingState renders the UI for the typing state
func (r *Renderer) renderTypingState(model game.Model) string {
	var sb strings.Builder

	// Add real-time stats
	if model.Stats.GetWPM() > 0 {
		sb.WriteString(r.statsDisplay.Render(model.Stats, true))
		sb.WriteString("\n\n")
	}

	// Add progress bar
	sb.WriteString(r.progressBar.RenderWithPercentage(model))
	sb.WriteString("\n\n")

	// Add text display
	sb.WriteString(r.textDisplay.Render(model))

	// Add help text
	sb.WriteString("\n\n")
	sb.WriteString(r.renderHelpText("Type the text above • ESC: quit"))

	return sb.String()
}

// renderFinishedState renders the UI for the finished state
func (r *Renderer) renderFinishedState(model game.Model) string {
	var sb strings.Builder

	// Render detailed stats
	sb.WriteString("\n\n")
	sb.WriteString(r.statsDisplay.RenderDetailed(model.Stats, model.Timer.ElapsedSeconds()))
	sb.WriteString("\n\n")

	// Render help text
	helpText := "ENTER: retry with same text • N: new text • ESC: quit"
	sb.WriteString(r.renderHelpText(helpText))

	return sb.String()
}

// renderHelpText renders help text with the current theme
func (r *Renderer) renderHelpText(text string) string {
	return r.styles.Help.Render(text)
}

// SetDimensions sets the renderer dimensions
func (r *Renderer) SetDimensions(width, height int) {
	r.width = width
	r.height = height
	r.progressBar.SetWidth(width / 3) // Use 1/3 of width for progress bar
	r.textDisplay.SetWidth(width)      // Pass width to text display for wrapping
}

// GetDimensions returns the current renderer dimensions
func (r *Renderer) GetDimensions() (width, height int) {
	return r.width, r.height
}

// SetTheme changes the current theme
func (r *Renderer) SetTheme(themeName string) bool {
	newStyles := styles.GetStyles(themeName)
	if themeName != r.themeName {
		r.themeName = themeName
		r.styles = newStyles

		// Update component styles
		r.textDisplay.UpdateStyles(newStyles)
		r.statsDisplay.UpdateStyles(newStyles)
		r.progressBar.UpdateTheme(&newStyles.Progress)

		return true
	}
	return false
}

// GetThemeName returns the current theme name
func (r *Renderer) GetThemeName() string {
	return r.themeName
}

// GetAvailableThemes returns a list of available themes
func (r *Renderer) GetAvailableThemes() []string {
	return styles.GetAvailableThemes()
}

// RenderTitleOnly renders just the title
func (r *Renderer) RenderTitleOnly() string {
	return r.renderTitle()
}

// RenderStatsOnly renders just the statistics
func (r *Renderer) RenderStatsOnly(model game.Model) string {
	return r.statsDisplay.Render(model.Stats, true)
}

// RenderProgressOnly renders just the progress bar
func (r *Renderer) RenderProgressOnly(model game.Model) string {
	return r.progressBar.RenderWithPercentage(model)
}

// RenderTextOnly renders just the text display
func (r *Renderer) RenderTextOnly(model game.Model) string {
	return r.textDisplay.Render(model)
}

// SetProgressBarCharSet sets the character set for the progress bar
func (r *Renderer) SetProgressBarCharSet(charSet components.ProgressBarCharSet) {
	r.progressBar.SetCharSet(charSet)
}

// GetProgressBarCharSet returns the current progress bar character set
func (r *Renderer) GetProgressBarCharSet() components.ProgressBarCharSet {
	return r.progressBar.GetCharSet()
}

// SetSimpleProgressBar sets a simple progress bar character set for better compatibility
func (r *Renderer) SetSimpleProgressBar() {
	r.progressBar.SetCharSet(components.SimpleCharSet())
}

// SetDefaultProgressBar sets the default progress bar character set
func (r *Renderer) SetDefaultProgressBar() {
	r.progressBar.SetCharSet(components.DefaultCharSet())
}

// GetStyles returns the current text styles
func (r *Renderer) GetStyles() styles.TextStyles {
	return r.styles
}