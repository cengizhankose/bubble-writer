package game

import (
	"time"

	"github.com/cengizhankose/bubble-writer/internal/analytics"
)

// Model represents the game state and data
type Model struct {
	// Game state
	State State `json:"state"`

	// Text data
	Text      string `json:"text"`
	TypedText string `json:"typed_text"`

	// Timer
	Timer *Timer `json:"timer"`

	// Statistics
	Stats Stats `json:"stats"`

	// Session-level keystroke analytics
	SessionLog *analytics.SessionLog `json:"-"`

	// UI dimensions
	Width  int `json:"width"`
	Height int `json:"height"`
}

// NewModel creates a new game model with the given text
func NewModel(text string) Model {
	stats := NewStats()
	stats.SetTotalChars(len(text))

	return Model{
		State:      ReadyState,
		Text:       text,
		TypedText:  "",
		Timer:      NewTimer(),
		Stats:      stats,
		SessionLog: analytics.NewSessionLog(text),
		Width:      80,
		Height:     24,
	}
}

// Start begins the typing session
func (m *Model) Start() {
	if m.State.CanStart() {
		m.State = TypingState
		m.Timer.Start()
		m.SessionLog.Start()
	}
}

// Finish completes the typing session
func (m *Model) Finish() {
	if m.State.IsActive() {
		m.State = FinishedState
		m.Timer.Stop()
		m.SessionLog.Finish()
		m.Stats.Calculate(
			m.Stats.CorrectChars,
			m.Stats.IncorrectChars,
			m.Stats.TotalChars,
			m.Timer.ElapsedMinutes(),
		)
	}
}

// Reset resets the game to initial state
func (m *Model) Reset(text string) {
	m.State = ReadyState
	m.Text = text
	m.TypedText = ""
	m.Timer.Reset()
	m.Stats.Reset()
	m.Stats.SetTotalChars(len(text))
	m.SessionLog.Reset(text)
}

// TypeChar processes a typed character
func (m *Model) TypeChar(char string) bool {
	if !m.State.IsActive() {
		return false
	}

	if len(m.TypedText) >= len(m.Text) {
		return false
	}

	pos := len(m.TypedText)
	expectedChar := string(m.Text[pos])
	isCorrect := char == expectedChar

	m.TypedText += char

	if isCorrect {
		m.Stats.AddCorrect()
	} else {
		m.Stats.AddIncorrect()
	}

	// Record keystroke in session log
	m.SessionLog.RecordKeystroke(pos, expectedChar, char, isCorrect)

	// Check if text is complete
	if len(m.TypedText) >= len(m.Text) {
		m.Finish()
	}

	return true
}

// Backspace removes the last typed character
func (m *Model) Backspace() bool {
	if !m.State.IsActive() || len(m.TypedText) == 0 {
		return false
	}

	// Remove the last character from typed text
	lastPos := len(m.TypedText) - 1
	lastChar := m.TypedText[lastPos]
	expectedChar := m.Text[lastPos]
	wasCorrect := lastChar == expectedChar

	m.TypedText = m.TypedText[:lastPos]

	// Update statistics
	if wasCorrect {
		m.Stats.RemoveCorrect()
	} else {
		m.Stats.RemoveIncorrect()
	}

	// Record backspace in session log
	m.SessionLog.RecordBackspace(lastPos, string(expectedChar), string(lastChar), wasCorrect)

	return true
}

// GetCurrentChar returns the character that should be typed next
func (m Model) GetCurrentChar() string {
	if len(m.TypedText) < len(m.Text) {
		return string(m.Text[len(m.TypedText)])
	}
	return ""
}

// GetProgress returns the progress as a percentage (0-1)
func (m Model) GetProgress() float64 {
	if m.Stats.TotalChars == 0 {
		return 0
	}
	return float64(len(m.TypedText)) / float64(m.Stats.TotalChars)
}

// GetProgressPercentage returns the progress as a percentage (0-100)
func (m Model) GetProgressPercentage() int {
	return int(m.GetProgress() * 100)
}

// IsComplete returns true if the entire text has been typed
func (m Model) IsComplete() bool {
	return len(m.TypedText) >= len(m.Text)
}

// UpdateRealTimeStats updates statistics during typing
func (m *Model) UpdateRealTimeStats() {
	if m.State.IsActive() {
		m.Stats.Calculate(
			m.Stats.CorrectChars,
			m.Stats.IncorrectChars,
			m.Stats.TotalChars,
			m.Timer.ElapsedMinutes(),
		)
	}
}

// GetRemainingChars returns the number of characters remaining
func (m Model) GetRemainingChars() int {
	return m.Stats.TotalChars - len(m.TypedText)
}

// GetTypingDuration returns the duration of the typing session
func (m Model) GetTypingDuration() time.Duration {
	return m.Timer.Elapsed()
}

// GetTypingSpeed returns characters per minute
func (m Model) GetTypingSpeed() float64 {
	duration := m.Timer.ElapsedMinutes()
	if duration > 0 {
		return float64(m.Stats.CorrectChars) / duration
	}
	return 0
}

// SetDimensions sets the UI dimensions
func (m *Model) SetDimensions(width, height int) {
	m.Width = width
	m.Height = height
}

// GetDimensions returns the current UI dimensions
func (m Model) GetDimensions() (width, height int) {
	return m.Width, m.Height
}

// CanType returns true if the user can type characters
func (m Model) CanType() bool {
	return m.State.IsActive() && !m.IsComplete()
}

// CanBackspace returns true if the user can use backspace
func (m Model) CanBackspace() bool {
	return m.State.IsActive() && len(m.TypedText) > 0
}