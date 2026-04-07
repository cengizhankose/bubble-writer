package styles

import (
	"github.com/charmbracelet/lipgloss"
)

// TextStyles holds all text styles used in the application
type TextStyles struct {
	Title     lipgloss.Style
	Correct   lipgloss.Style
	Incorrect lipgloss.Style
	Upcoming  lipgloss.Style
	Current   lipgloss.Style
	Stats     lipgloss.Style
	Help      lipgloss.Style
	Progress  lipgloss.Style
	Error     lipgloss.Style
}

// DefaultStyles returns the default text styles
func DefaultStyles() TextStyles {
	return TextStyles{
		Title: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#1D1F21")).
			Padding(0, 2).
			Bold(true),
		Correct: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#50FA7B")).
			Bold(true),
		Incorrect: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF5555")).
			Bold(true),
		Upcoming: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6272A4")),
		Current: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#44475A")).
			Bold(true),
		Stats: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#8BE9FD")).
			Italic(true),
		Help: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6272A4")).
			Italic(true),
		Progress: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#50FA7B")).
			Background(lipgloss.Color("#44475A")),
		Error: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF5555")).
			Background(lipgloss.Color("#1D1F21")).
			Bold(true).
			Padding(0, 1).
			Border(lipgloss.RoundedBorder()),
	}
}

// LightStyles returns light theme styles
func LightStyles() TextStyles {
	return TextStyles{
		Title: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#4A90E2")).
			Padding(0, 2).
			Bold(true),
		Correct: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#27AE60")).
			Bold(true),
		Incorrect: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E74C3C")).
			Bold(true),
		Upcoming: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7F8C8D")),
		Current: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#4A90E2")).
			Bold(true),
		Stats: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#2C3E50")).
			Italic(true),
		Help: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7F8C8D")).
			Italic(true),
		Progress: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#27AE60")).
			Background(lipgloss.Color("#ECF0F1")),
		Error: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E74C3C")).
			Background(lipgloss.Color("#FFFFFF")).
			Bold(true).
			Padding(0, 1).
			Border(lipgloss.RoundedBorder()),
	}
}

// CyberpunkStyles returns cyberpunk theme styles
func CyberpunkStyles() TextStyles {
	return TextStyles{
		Title: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF00FF")).
			Background(lipgloss.Color("#0A0A0A")).
			Padding(0, 2).
			Bold(true).
			Blink(true),
		Correct: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00FFFF")).
			Bold(true),
		Incorrect: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF0080")).
			Bold(true),
		Upcoming: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF00FF")),
		Current: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#000000")).
			Background(lipgloss.Color("#00FFFF")).
			Bold(true),
		Stats: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFF00")).
			Italic(true),
		Help: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF00FF")).
			Italic(true),
		Progress: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00FFFF")).
			Background(lipgloss.Color("#FF00FF")),
		Error: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF0000")).
			Background(lipgloss.Color("#000000")).
			Bold(true).
			Padding(0, 1).
			Border(lipgloss.RoundedBorder()),
	}
}

// MonochromeStyles returns monochrome theme styles
func MonochromeStyles() TextStyles {
	return TextStyles{
		Title: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#000000")).
			Padding(0, 2).
			Bold(true),
		Correct: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Bold(true),
		Incorrect: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#666666")).
			Bold(true),
		Upcoming: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#999999")),
		Current: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#000000")).
			Background(lipgloss.Color("#FFFFFF")).
			Bold(true),
		Stats: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#CCCCCC")).
			Italic(true),
		Help: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#999999")).
			Italic(true),
		Progress: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#333333")),
		Error: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#333333")).
			Bold(true).
			Padding(0, 1).
			Border(lipgloss.RoundedBorder()),
	}
}

// GetStyles returns styles for the specified theme
func GetStyles(theme string) TextStyles {
	switch theme {
	case "light":
		return LightStyles()
	case "cyberpunk":
		return CyberpunkStyles()
	case "monochrome":
		return MonochromeStyles()
	default:
		return DefaultStyles() // dracula
	}
}

// GetAvailableThemes returns a list of available theme names
func GetAvailableThemes() []string {
	return []string{"dracula", "light", "cyberpunk", "monochrome"}
}