package components

import (
	"fmt"
	"strings"

	"github.com/cengizhankose/bubble-writer/internal/game"
	"github.com/cengizhankose/bubble-writer/internal/styles"
)

// StatsDisplay handles the rendering of typing statistics
type StatsDisplay struct {
	styles styles.TextStyles
}

// NewStatsDisplay creates a new stats display component
func NewStatsDisplay(themeStyles styles.TextStyles) *StatsDisplay {
	return &StatsDisplay{
		styles: themeStyles,
	}
}

// Render renders the statistics display
func (sd *StatsDisplay) Render(stats game.Stats, showRealTime bool) string {
	if !showRealTime && stats.WPM == 0 {
		return ""
	}

	var sb strings.Builder

	// Format WPM and accuracy
	wpm := stats.GetWPM()
	accuracy := stats.GetAccuracy()

	sb.WriteString(sd.styles.Stats.Render(fmt.Sprintf("WPM: %.1f | Accuracy: %.1f%%", wpm, accuracy)))

	return sb.String()
}

// RenderDetailed renders detailed statistics for the finished state
func (sd *StatsDisplay) RenderDetailed(stats game.Stats, duration float64) string {
	var sb strings.Builder

	sb.WriteString("🎉 Great job! You finished the text!\n\n")

	// Character Accuracy Container
	charStats := []string{
		fmt.Sprintf("Characters Typed: %d", stats.CorrectChars+stats.IncorrectChars),
		fmt.Sprintf("Correct: %d", stats.CorrectChars),
		fmt.Sprintf("Wrong: %d", stats.IncorrectChars),
		fmt.Sprintf("Corrected Errors: %d", stats.GetCorrectedErrors()),
		fmt.Sprintf("Accuracy: %.1f%%", stats.GetAccuracy()),
	}
	charBlock := strings.Join(charStats, "\n")
	sb.WriteString(sd.styles.Stats.Render(charBlock))
	sb.WriteString("\n\n")

	// Time & WPM Container
	timeStats := []string{
		fmt.Sprintf("Time: %ds", int(duration)),
		fmt.Sprintf("WPM: %.1f", stats.GetWPM()),
	}
	timeBlock := strings.Join(timeStats, "\n")
	sb.WriteString(sd.styles.Stats.Render(timeBlock))

	return sb.String()
}

// RenderProgress renders a progress indicator
func (sd *StatsDisplay) RenderProgress(current, total int) string {
	if total == 0 {
		return ""
	}

	percentage := float64(current) / float64(total) * 100
	progressText := fmt.Sprintf("Progress: %d/%d (%.1f%%)", current, total, percentage)
	return sd.styles.Stats.Render(progressText)
}

// RenderErrorRate renders the error rate
func (sd *StatsDisplay) RenderErrorRate(stats game.Stats) string {
	errorRate := stats.GetErrorRate()
	return sd.styles.Stats.Render(fmt.Sprintf("Error Rate: %.1f%%", errorRate))
}

// UpdateStyles updates the styles used by this component
func (sd *StatsDisplay) UpdateStyles(newStyles styles.TextStyles) {
	sd.styles = newStyles
}

// GetStyles returns the current styles
func (sd *StatsDisplay) GetStyles() styles.TextStyles {
	return sd.styles
}