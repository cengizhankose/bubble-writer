package components

import (
	"fmt"
	"strings"

	"github.com/cengizhankose/bubble-writer/internal/game"
	"github.com/charmbracelet/lipgloss"
)

// ProgressBar handles the rendering of a progress bar
type ProgressBar struct {
	theme    *lipgloss.Style
	width    int
	charSet  ProgressBarCharSet
}

// ProgressBarCharSet defines the characters used for the progress bar
type ProgressBarCharSet struct {
	Filled  string
	Empty   string
	Current string
}

// DefaultCharSet returns the default character set for the progress bar
func DefaultCharSet() ProgressBarCharSet {
	return ProgressBarCharSet{
		Filled:  "█",
		Empty:   "░",
		Current: "▓",
	}
}

// SimpleCharSet returns a simple character set compatible with most terminals
func SimpleCharSet() ProgressBarCharSet {
	return ProgressBarCharSet{
		Filled:  "=",
		Empty:   "-",
		Current: ">",
	}
}

// NewProgressBar creates a new progress bar component
func NewProgressBar(theme *lipgloss.Style, width int) *ProgressBar {
	return &ProgressBar{
		theme:   theme,
		width:   width,
		charSet: DefaultCharSet(),
	}
}

// Render renders the progress bar
func (pb *ProgressBar) Render(model game.Model) string {
	if model.State == game.ReadyState {
		return ""
	}

	progress := model.GetProgress()
	return pb.renderProgress(progress)
}

// renderProgress renders the progress bar with the given progress value (0-1)
func (pb *ProgressBar) renderProgress(progress float64) string {
	return pb.renderProgressWithWidth(progress, pb.width)
}

// renderProgressWithWidth renders a progress bar at the specified width
func (pb *ProgressBar) renderProgressWithWidth(progress float64, width int) string {
	if width <= 0 {
		return ""
	}

	filledWidth := int(progress * float64(width))
	if filledWidth > width {
		filledWidth = width
	}

	var sb strings.Builder

	// Add filled portion
	for i := 0; i < filledWidth && i < width; i++ {
		sb.WriteString(pb.charSet.Filled)
	}

	// Add current position indicator if not complete
	if filledWidth < width {
		sb.WriteString(pb.charSet.Current)
		filledWidth++
	}

	// Add empty portion
	for i := filledWidth; i < width; i++ {
		sb.WriteString(pb.charSet.Empty)
	}

	// Apply theme styling
	return pb.theme.Render(sb.String())
}

// RenderWithPercentage renders the progress bar with percentage
func (pb *ProgressBar) RenderWithPercentage(model game.Model) string {
	if model.State == game.ReadyState {
		return ""
	}

	progress := model.GetProgress()
	percentage := int(progress * 100)

	var sb strings.Builder

	// Add percentage
	sb.WriteString(fmt.Sprintf("%d%% ", percentage))

	// Add progress bar using a local width to avoid mutating pb.width
	barWidth := pb.width - 4 // Leave space for percentage
	if barWidth > 0 {
		sb.WriteString(pb.renderProgressWithWidth(progress, barWidth))
	}

	return sb.String()
}

// SetWidth sets the width of the progress bar
func (pb *ProgressBar) SetWidth(width int) {
	pb.width = width
}

// GetWidth returns the current width of the progress bar
func (pb *ProgressBar) GetWidth() int {
	return pb.width
}

// SetCharSet sets the character set for the progress bar
func (pb *ProgressBar) SetCharSet(charSet ProgressBarCharSet) {
	pb.charSet = charSet
}

// GetCharSet returns the current character set
func (pb *ProgressBar) GetCharSet() ProgressBarCharSet {
	return pb.charSet
}

// UpdateTheme updates the theme used by this component
func (pb *ProgressBar) UpdateTheme(theme *lipgloss.Style) {
	pb.theme = theme
}

// GetTheme returns the current theme
func (pb *ProgressBar) GetTheme() *lipgloss.Style {
	return pb.theme
}

// RenderCompact renders a compact version of the progress bar
func (pb *ProgressBar) RenderCompact(model game.Model) string {
	if model.State == game.ReadyState {
		return ""
	}

	progress := model.GetProgress()
	percentage := int(progress * 100)
	current := len(model.TypedText)
	total := model.Stats.TotalChars

	return fmt.Sprintf("[%d/%d] %d%%", current, total, percentage)
}