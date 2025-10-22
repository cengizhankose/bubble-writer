package main

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Game states
type gameState int

const (
	readyState gameState = iota
	typingState
	finishedState
)

// Typewriter game model
type model struct {
	text           string
	typedText      string
	state          gameState
	startTime      time.Time
	endTime        time.Time
	totalChars     int
	correctChars   int
	incorrectChars int
	wpm            float64
	accuracy       float64
	width          int
	height         int
}

// Sample texts for typing practice
var sampleTexts = []string{
	"The quick brown fox jumps over the lazy dog. This pangram sentence contains every letter of the alphabet at least once.",
	"Technology has revolutionized the way we communicate, work, and live our daily lives in the modern world.",
	"Learning to type quickly and accurately is a valuable skill that can improve your productivity significantly.",
	"In the depths of winter, I finally learned that there was in me an invincible summer.",
	"The only way to do great work is to love what you do. If you haven't found it yet, keep looking.",
}

// Messages for game events
type tickMsg time.Time

// Styling
var (
	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#1D1F21")).
			Padding(0, 2).
			Bold(true)

	correctStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#50FA7B")).
			Bold(true)

	incorrectStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF5555")).
			Bold(true)

	upcomingStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6272A4"))

	currentStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#44475A")).
			Bold(true)

	statsStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#8BE9FD")).
			Italic(true)

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6272A4")).
			Italic(true)
)

// NewModel creates an initial game model
func NewModel() model {
	text := sampleTexts[0] // Start with first text

	return model{
		text:           text,
		typedText:      "",
		state:          readyState,
		totalChars:     len(text),
		correctChars:   0,
		incorrectChars: 0,
		width:          80,
		height:         24,
	}
}

// Init initializes the model
func (m model) Init() tea.Cmd {
	return nil
}

// Update handles incoming messages
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		switch m.state {
		case readyState:
			return m.handleReadyState(msg)
		case typingState:
			return m.handleTypingState(msg)
		case finishedState:
			return m.handleFinishedState(msg)
		}

	case tickMsg:
		if m.state == typingState {
			m.calculateStats()
		}
		return m, tickCmd()
	}

	return m, nil
}

// handleReadyState handles input when game is ready to start
func (m model) handleReadyState(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEnter, tea.KeySpace:
		m.state = typingState
		m.startTime = time.Now()
		return m, tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
	case tea.KeyCtrlC, tea.KeyEsc:
		return m, tea.Quit
	}
	return m, nil
}

// handleTypingState handles input during active typing
func (m model) handleTypingState(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC, tea.KeyEsc:
		return m, tea.Quit
	case tea.KeyBackspace:
		if len(m.typedText) > 0 {
			// Remove the last character and update stats
			lastChar := m.typedText[len(m.typedText)-1]
			expectedChar := m.text[len(m.typedText)-1]

			m.typedText = m.typedText[:len(m.typedText)-1]

			if lastChar == expectedChar {
				m.correctChars--
			} else {
				m.incorrectChars--
			}
		}
		return m, nil
	}

	// Handle character input (including space)
	if len(msg.String()) == 1 {
		if len(m.typedText) < len(m.text) {
			char := msg.String()
			expectedChar := string(m.text[len(m.typedText)])

			m.typedText += char

			if char == expectedChar {
				m.correctChars++
			} else {
				m.incorrectChars++
			}

			// Check if text is complete
			if len(m.typedText) >= len(m.text) {
				m.finishGame()
			}
		}
	}

	return m, nil
}

// handleFinishedState handles input when game is finished
func (m model) handleFinishedState(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter", "r":
		// Reset game with same text
		return NewModel(), nil
	case "n":
		// Next text
		return NewModel(), nil
	case "ctrl+c", "esc":
		return m, tea.Quit
	}
	return m, nil
}

// finishGame ends the current typing session
func (m *model) finishGame() {
	m.state = finishedState
	m.endTime = time.Now()
	m.calculateStats()
}

// calculateStats computes WPM and accuracy
func (m *model) calculateStats() {
	if m.state == typingState {
		duration := time.Since(m.startTime).Minutes()
		if duration > 0 {
			// WPM = (correct characters / 5) / minutes
			m.wpm = float64(m.correctChars) / 5.0 / duration
		}
	}

	if m.totalChars > 0 {
		m.accuracy = float64(m.correctChars) / float64(m.correctChars+m.incorrectChars) * 100
	}
}

// tickCmd returns a command that ticks every second
func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// View renders the game UI
func (m model) View() string {
	var s strings.Builder

	// Title
	s.WriteString(titleStyle.Render("⌨️  Bubble Writer - Typing Practice"))
	s.WriteString("\n\n")

	switch m.state {
	case readyState:
		s.WriteString(m.renderReadyState())
	case typingState:
		s.WriteString(m.renderTypingState())
	case finishedState:
		s.WriteString(m.renderFinishedState())
	}

	return s.String()
}

// renderReadyState shows the initial screen
func (m model) renderReadyState() string {
	var s strings.Builder

	s.WriteString("Get ready to type!\n\n")
	s.WriteString("Text to type:\n\n")
	s.WriteString(upcomingStyle.Render(m.text))
	s.WriteString("\n\n")
	s.WriteString(helpStyle.Render("Press ENTER or SPACE to start typing"))

	return s.String()
}

// renderTypingState shows the active typing interface
func (m model) renderTypingState() string {
	var s strings.Builder

	// Stats
	if m.wpm > 0 {
		s.WriteString(fmt.Sprintf("WPM: %.1f | Accuracy: %.1f%%\n\n", m.wpm, m.accuracy))
	}

	// Simple character-by-character rendering
	for i, char := range m.text {
		if i < len(m.typedText) {
			// Already typed character
			if m.typedText[i] == byte(char) {
				s.WriteString(correctStyle.Render(string(char)))
			} else {
				s.WriteString(incorrectStyle.Render(string(char)))
			}
		} else if i == len(m.typedText) {
			// Current character to type
			s.WriteString(currentStyle.Render(string(char)))
		} else {
			// Upcoming character
			s.WriteString(upcomingStyle.Render(string(char)))
		}
	}

	s.WriteString("\n\n")
	s.WriteString(helpStyle.Render("Type the text above • ESC: quit"))

	return s.String()
}

// renderFinishedState shows the results
func (m model) renderFinishedState() string {
	var s strings.Builder

	s.WriteString("🎉 Great job! You finished the text!\n\n")
	s.WriteString(statsStyle.Render(fmt.Sprintf("Final Stats:\nWPM: %.1f\nAccuracy: %.1f%%\nTime: %v",
		m.wpm, m.accuracy, m.endTime.Sub(m.startTime).Round(time.Second))))
	s.WriteString("\n\n")
	s.WriteString(helpStyle.Render("ENTER: retry with same text • N: new text • ESC: quit"))

	return s.String()
}

func main() {
	p := tea.NewProgram(NewModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v", err)
	}
}
