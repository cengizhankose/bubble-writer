package analytics

import (
	"time"
)

// Keystroke records a single keystroke event during a session.
type Keystroke struct {
	Position     int    // character position in the text
	Expected     string // the character that should have been typed
	Actual       string // the character that was actually typed
	IsCorrect    bool
	IsBackspace  bool
	TimestampMS  int64 // milliseconds since session start
}

// SessionLog accumulates keystroke data during a single game session.
type SessionLog struct {
	ID           string
	Text         string
	StartedAt    time.Time
	FinishedAt   time.Time
	Keystrokes   []Keystroke
	startNano    int64 // for relative timestamps
}

// NewSessionLog creates a new session log for the given text.
func NewSessionLog(text string) *SessionLog {
	return &SessionLog{
		Text:       text,
		Keystrokes: make([]Keystroke, 0, len(text)),
	}
}

// Start marks the session as started.
func (s *SessionLog) Start() {
	s.StartedAt = time.Now()
	s.startNano = s.StartedAt.UnixNano()
}

// Finish marks the session as finished.
func (s *SessionLog) Finish() {
	s.FinishedAt = time.Now()
}

// RecordKeystroke logs a single character typed by the user.
func (s *SessionLog) RecordKeystroke(position int, expected, actual string, isCorrect bool) {
	s.Keystrokes = append(s.Keystrokes, Keystroke{
		Position:    position,
		Expected:    expected,
		Actual:      actual,
		IsCorrect:   isCorrect,
		IsBackspace: false,
		TimestampMS: s.elapsedMS(),
	})
}

// RecordBackspace logs a backspace event.
func (s *SessionLog) RecordBackspace(position int, expected, removed string, wasCorrect bool) {
	s.Keystrokes = append(s.Keystrokes, Keystroke{
		Position:    position,
		Expected:    expected,
		Actual:      removed,
		IsCorrect:   wasCorrect,
		IsBackspace: true,
		TimestampMS: s.elapsedMS(),
	})
}

// MistypedPairs returns aggregated mistype counts for this session.
// Key is "expected->actual", value is the count.
func (s *SessionLog) MistypedPairs() map[[2]string]int {
	pairs := make(map[[2]string]int)
	for _, ks := range s.Keystrokes {
		if !ks.IsCorrect && !ks.IsBackspace {
			key := [2]string{ks.Expected, ks.Actual}
			pairs[key]++
		}
	}
	return pairs
}

// MistypedChars returns characters the user mistyped (expected chars only).
func (s *SessionLog) MistypedChars() map[string]int {
	chars := make(map[string]int)
	for _, ks := range s.Keystrokes {
		if !ks.IsCorrect && !ks.IsBackspace {
			chars[ks.Expected]++
		}
	}
	return chars
}

// TotalMistypes returns the total number of incorrect keystrokes (excluding backspaces).
func (s *SessionLog) TotalMistypes() int {
	count := 0
	for _, ks := range s.Keystrokes {
		if !ks.IsCorrect && !ks.IsBackspace {
			count++
		}
	}
	return count
}

// Reset clears the session log for reuse with a new text.
func (s *SessionLog) Reset(text string) {
	s.ID = ""
	s.Text = text
	s.StartedAt = time.Time{}
	s.FinishedAt = time.Time{}
	s.Keystrokes = s.Keystrokes[:0]
	s.startNano = 0
}

func (s *SessionLog) elapsedMS() int64 {
	if s.startNano == 0 {
		return 0
	}
	return (time.Now().UnixNano() - s.startNano) / int64(time.Millisecond)
}
