package components

import (
	"fmt"
	"strings"

	"github.com/cengizhankose/bubble-writer/internal/game"
	"github.com/cengizhankose/bubble-writer/internal/styles"
)

// TextDisplay handles the rendering of the typing text
type TextDisplay struct {
	styles styles.TextStyles
	width  int
}

// NewTextDisplay creates a new text display component
func NewTextDisplay(themeStyles styles.TextStyles) *TextDisplay {
	return &TextDisplay{
		styles: themeStyles,
		width:  80, // Default width
	}
}

// Render renders the text with appropriate highlighting
func (td *TextDisplay) Render(model game.Model) string {
	if model.State == game.ReadyState {
		return td.renderReadyText(model.Text)
	}

	return td.renderTypingText(model)
}

// renderReadyText renders the text in the ready state
func (td *TextDisplay) renderReadyText(text string) string {
	var sb strings.Builder

	sb.WriteString("Get ready to type!\n\n")
	sb.WriteString("Text to type:\n\n")

	// Wrap the text based on window width
	wrappedLines := td.wrapText(text, td.width-4) // Leave some margin
	for _, line := range wrappedLines {
		sb.WriteString(td.styles.Upcoming.Render(line))
		if line != wrappedLines[len(wrappedLines)-1] {
			sb.WriteString("\n")
		}
	}

	return sb.String()
}

// renderTypingText renders the text during typing with character-by-character highlighting
func (td *TextDisplay) renderTypingText(model game.Model) string {
	text := model.Text
	typedText := model.TypedText

	// First, split the text into words to preserve word boundaries when wrapping
	words := strings.Split(text, " ")
	var lines []string
	var currentLine strings.Builder
	currentLineWidth := 0
	maxWidth := td.width - 4 // Leave some margin

	for i, word := range words {
		wordLength := len(word)
		if i > 0 {
			wordLength++ // Account for space
		}

		if currentLineWidth+wordLength > maxWidth && currentLineWidth > 0 {
			lines = append(lines, currentLine.String())
			currentLine.Reset()
			currentLineWidth = 0
		}

		if i > 0 && currentLineWidth > 0 {
			currentLine.WriteString(" ")
			currentLineWidth++
		}
		currentLine.WriteString(word)
		currentLineWidth += len(word)
	}

	if currentLine.Len() > 0 {
		lines = append(lines, currentLine.String())
	}

	// Now render each line with character-by-character highlighting
	var renderedLines []string
	textIndex := 0

	for _, line := range lines {
		renderedLine := td.renderLineWithHighlighting(line, typedText, &textIndex)
		renderedLines = append(renderedLines, renderedLine)
	}

	return strings.Join(renderedLines, "\n")
}

// RenderWithStats renders the text with statistics above it
func (td *TextDisplay) RenderWithStats(model game.Model) string {
	var sb strings.Builder

	// Add stats if we're typing and have some data
	if model.State == game.TypingState && model.Stats.GetWPM() > 0 {
		statsText := td.renderStats(model.Stats)
		sb.WriteString(statsText)
		sb.WriteString("\n\n")
	}

	// Render the text
	sb.WriteString(td.Render(model))

	// Add help text
	sb.WriteString("\n\n")
	if model.State == game.TypingState {
		sb.WriteString(td.styles.Help.Render("Type the text above • ESC: quit"))
	}

	return sb.String()
}

// renderStats formats the statistics for display
func (td *TextDisplay) renderStats(stats game.Stats) string {
	wpm := stats.GetWPM()
	accuracy := stats.GetAccuracy()
	return td.styles.Stats.Render(fmt.Sprintf("WPM: %.1f | Accuracy: %.1f%%", wpm, accuracy))
}

// UpdateStyles updates the styles used by this component
func (td *TextDisplay) UpdateStyles(newStyles styles.TextStyles) {
	td.styles = newStyles
}

// GetStyles returns the current styles
func (td *TextDisplay) GetStyles() styles.TextStyles {
	return td.styles
}

// SetWidth updates the window width for text wrapping
func (td *TextDisplay) SetWidth(width int) {
	td.width = width
}

// wrapText wraps text to the specified width
func (td *TextDisplay) wrapText(text string, width int) []string {
	if width <= 0 {
		return []string{text}
	}

	words := strings.Split(text, " ")
	var lines []string
	var currentLine strings.Builder
	currentLineWidth := 0

	for i, word := range words {
		wordLength := len(word)
		if i > 0 {
			wordLength++ // Account for space
		}

		if currentLineWidth+wordLength > width && currentLineWidth > 0 {
			lines = append(lines, currentLine.String())
			currentLine.Reset()
			currentLineWidth = 0
		}

		if i > 0 && currentLineWidth > 0 {
			currentLine.WriteString(" ")
			currentLineWidth++
		}
		currentLine.WriteString(word)
		currentLineWidth += len(word)
	}

	if currentLine.Len() > 0 {
		lines = append(lines, currentLine.String())
	}

	return lines
}

// renderLineWithHighlighting renders a single line with character-by-character highlighting
func (td *TextDisplay) renderLineWithHighlighting(line, typedText string, textIndex *int) string {
	var sb strings.Builder

	for _, char := range line {
		if *textIndex < len(typedText) {
			// Already typed character
			if typedText[*textIndex] == byte(char) {
				sb.WriteString(td.styles.Correct.Render(string(char)))
			} else {
				sb.WriteString(td.styles.Incorrect.Render(string(char)))
			}
		} else if *textIndex == len(typedText) {
			// Current character to type
			sb.WriteString(td.styles.Current.Render(string(char)))
		} else {
			// Upcoming character
			sb.WriteString(td.styles.Upcoming.Render(string(char)))
		}
		(*textIndex)++
	}

	return sb.String()
}