package ui

import (
	"github.com/charmbracelet/lipgloss"
)

// Theme represents a color theme for the application
type Theme struct {
	Name        string `json:"name"`
	Title       lipgloss.Style `json:"-"`
	Correct     lipgloss.Style `json:"-"`
	Incorrect   lipgloss.Style `json:"-"`
	Upcoming    lipgloss.Style `json:"-"`
	Current     lipgloss.Style `json:"-"`
	Stats       lipgloss.Style `json:"-"`
	Help        lipgloss.Style `json:"-"`
	Progress    lipgloss.Style `json:"-"`
	Background  lipgloss.Style `json:"-"`
	Foreground  lipgloss.Style `json:"-"`
}

// ThemeManager manages application themes
type ThemeManager struct {
	themes map[string]Theme
	current string
}

// NewThemeManager creates a new theme manager with default themes
func NewThemeManager() *ThemeManager {
	tm := &ThemeManager{
		themes: make(map[string]Theme),
	}

	// Add default themes
	tm.addDefaultThemes()

	// Set default theme
	tm.current = "dracula"

	return tm
}

// GetTheme returns the current theme
func (tm *ThemeManager) GetTheme() Theme {
	return tm.themes[tm.current]
}

// SetTheme sets the current theme by name
func (tm *ThemeManager) SetTheme(name string) bool {
	if _, exists := tm.themes[name]; exists {
		tm.current = name
		return true
	}
	return false
}

// GetAvailableThemes returns a list of available theme names
func (tm *ThemeManager) GetAvailableThemes() []string {
	themes := make([]string, 0, len(tm.themes))
	for name := range tm.themes {
		themes = append(themes, name)
	}
	return themes
}

// AddTheme adds a new theme
func (tm *ThemeManager) AddTheme(name string, theme Theme) {
	tm.themes[name] = theme
}

// GetCurrentThemeName returns the name of the current theme
func (tm *ThemeManager) GetCurrentThemeName() string {
	return tm.current
}

// addDefaultThemes adds the built-in themes
func (tm *ThemeManager) addDefaultThemes() {
	// Dracula theme
	tm.themes["dracula"] = Theme{
		Name: "Dracula",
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
		Background: lipgloss.NewStyle().
			Background(lipgloss.Color("#282A36")),
		Foreground: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F8F8F2")),
	}

	// Light theme
	tm.themes["light"] = Theme{
		Name: "Light",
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
		Background: lipgloss.NewStyle().
			Background(lipgloss.Color("#FFFFFF")),
		Foreground: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#2C3E50")),
	}

	// Cyberpunk theme
	tm.themes["cyberpunk"] = Theme{
		Name: "Cyberpunk",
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
		Background: lipgloss.NewStyle().
			Background(lipgloss.Color("#0A0A0A")),
		Foreground: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")),
	}

	// Monochrome theme
	tm.themes["monochrome"] = Theme{
		Name: "Monochrome",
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
		Background: lipgloss.NewStyle().
			Background(lipgloss.Color("#000000")),
		Foreground: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")),
	}
}

// GetThemeNames returns all available theme names
func GetThemeNames() []string {
	tm := NewThemeManager()
	return tm.GetAvailableThemes()
}

// ValidateTheme checks if a theme name is valid
func ValidateTheme(name string) bool {
	tm := NewThemeManager()
	_, exists := tm.themes[name]
	return exists
}