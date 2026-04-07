package components

import (
	"fmt"
	"strings"

	"github.com/cengizhankose/bubble-writer/internal/styles"
)

// ErrorBanner handles the rendering of error messages
type ErrorBanner struct {
	styles   styles.TextStyles
	message  string
	visible  bool
}

// NewErrorBanner creates a new error banner component
func NewErrorBanner(themeStyles styles.TextStyles) *ErrorBanner {
	return &ErrorBanner{
		styles:  themeStyles,
		message: "",
		visible: false,
	}
}

// SetError sets the error message and makes the banner visible
func (eb *ErrorBanner) SetError(message string) {
	eb.message = message
	eb.visible = true
}

// Clear clears the error message and hides the banner
func (eb *ErrorBanner) Clear() {
	eb.message = ""
	eb.visible = false
}

// IsVisible returns true if the banner is currently visible
func (eb *ErrorBanner) IsVisible() bool {
	return eb.visible
}

// Render renders the error banner
func (eb *ErrorBanner) Render() string {
	if !eb.visible || eb.message == "" {
		return ""
	}

	var sb strings.Builder

	// Create error box with borders
	errorText := fmt.Sprintf("❌ ERROR: %s", eb.message)
	lines := strings.Split(errorText, "\n")

	maxWidth := 0
	for _, line := range lines {
		if len(line) > maxWidth {
			maxWidth = len(line)
		}
	}

	// Ensure minimum width
	if maxWidth < 20 {
		maxWidth = 20
	}

	// Top border
	sb.WriteString(eb.styles.Error.Render("┌" + strings.Repeat("─", maxWidth+2) + "┐"))
	sb.WriteString("\n")

	// Content lines
	for _, line := range lines {
		paddedLine := fmt.Sprintf("│ %-*s │", maxWidth, line)
		sb.WriteString(eb.styles.Error.Render(paddedLine))
		sb.WriteString("\n")
	}

	// Bottom border
	sb.WriteString(eb.styles.Error.Render("└" + strings.Repeat("─", maxWidth+2) + "┘"))

	return sb.String()
}

// RenderWithRetry renders the error banner with retry option
func (eb *ErrorBanner) RenderWithRetry(retryAction string) string {
	if !eb.visible || eb.message == "" {
		return ""
	}

	var sb strings.Builder

	// Create error box with borders
	errorText := fmt.Sprintf("❌ ERROR: %s", eb.message)
	retryText := fmt.Sprintf("💡 Press '%s' to retry", retryAction)
	lines := []string{errorText, "", retryText}

	maxWidth := 0
	for _, line := range lines {
		if len(line) > maxWidth {
			maxWidth = len(line)
		}
	}

	// Ensure minimum width
	if maxWidth < 30 {
		maxWidth = 30
	}

	// Top border
	sb.WriteString(eb.styles.Error.Render("┌" + strings.Repeat("─", maxWidth+2) + "┐"))
	sb.WriteString("\n")

	// Content lines
	for _, line := range lines {
		var paddedLine string
		if line == "" {
			paddedLine = fmt.Sprintf("│ %-*s │", maxWidth, "")
		} else {
			paddedLine = fmt.Sprintf("│ %-*s │", maxWidth, line)
		}
		sb.WriteString(eb.styles.Error.Render(paddedLine))
		sb.WriteString("\n")
	}

	// Bottom border
	sb.WriteString(eb.styles.Error.Render("└" + strings.Repeat("─", maxWidth+2) + "┘"))

	return sb.String()
}

// UpdateStyles updates the styles used by this component
func (eb *ErrorBanner) UpdateStyles(newStyles styles.TextStyles) {
	eb.styles = newStyles
}

// GetStyles returns the current styles
func (eb *ErrorBanner) GetStyles() styles.TextStyles {
	return eb.styles
}