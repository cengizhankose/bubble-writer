package game

import "testing"

func TestNewModel(t *testing.T) {
	text := "hello world"
	m := NewModel(text)

	if m.Text != text {
		t.Errorf("expected text %q, got %q", text, m.Text)
	}
	if m.TypedText != "" {
		t.Error("typed text should be empty initially")
	}
	if m.State != ReadyState {
		t.Error("initial state should be ReadyState")
	}
	if m.Stats.TotalChars != len(text) {
		t.Errorf("expected %d total chars, got %d", len(text), m.Stats.TotalChars)
	}
}

func TestModelStart(t *testing.T) {
	m := NewModel("test")
	m.Start()
	if m.State != TypingState {
		t.Error("state should be TypingState after Start")
	}
	if !m.Timer.IsRunning() {
		t.Error("timer should be running after Start")
	}
}

func TestModelStartOnlyFromReady(t *testing.T) {
	m := NewModel("test")
	m.State = FinishedState
	m.Start()
	if m.State != FinishedState {
		t.Error("Start should not change state from FinishedState")
	}
}

func TestModelTypeChar(t *testing.T) {
	m := NewModel("abc")
	m.Start()

	ok := m.TypeChar("a")
	if !ok {
		t.Error("TypeChar should return true for valid input")
	}
	if m.TypedText != "a" {
		t.Errorf("expected typed text %q, got %q", "a", m.TypedText)
	}
	if m.Stats.CorrectChars != 1 {
		t.Error("correct chars should be 1 after typing correct char")
	}

	m.TypeChar("x") // wrong char
	if m.Stats.IncorrectChars != 1 {
		t.Error("incorrect chars should be 1 after typing wrong char")
	}
}

func TestModelTypeCharCompletesGame(t *testing.T) {
	m := NewModel("ab")
	m.Start()

	m.TypeChar("a")
	m.TypeChar("b")

	if m.State != FinishedState {
		t.Error("game should finish when all chars typed")
	}
}

func TestModelTypeCharNotActive(t *testing.T) {
	m := NewModel("test")
	// Don't start - should not accept input
	ok := m.TypeChar("t")
	if ok {
		t.Error("TypeChar should return false when not active")
	}
}

func TestModelBackspace(t *testing.T) {
	m := NewModel("abc")
	m.Start()

	m.TypeChar("a")
	m.TypeChar("x") // wrong

	ok := m.Backspace()
	if !ok {
		t.Error("Backspace should return true")
	}
	if m.TypedText != "a" {
		t.Errorf("expected typed text %q after backspace, got %q", "a", m.TypedText)
	}
	if m.Stats.IncorrectChars != 0 {
		t.Error("incorrect chars should be 0 after backspacing wrong char")
	}

	m.Backspace()
	if m.Stats.CorrectChars != 0 {
		t.Error("correct chars should be 0 after backspacing correct char")
	}
}

func TestModelBackspaceEmpty(t *testing.T) {
	m := NewModel("test")
	m.Start()

	ok := m.Backspace()
	if ok {
		t.Error("Backspace should return false on empty typed text")
	}
}

func TestModelGetProgress(t *testing.T) {
	m := NewModel("1234567890")
	m.Start()

	m.TypeChar("1")
	m.TypeChar("2")
	m.TypeChar("3")

	progress := m.GetProgress()
	if progress != 0.3 {
		t.Errorf("expected 0.3 progress, got %f", progress)
	}

	if m.GetProgressPercentage() != 30 {
		t.Errorf("expected 30%%, got %d%%", m.GetProgressPercentage())
	}
}

func TestModelReset(t *testing.T) {
	m := NewModel("abc")
	m.Start()
	m.TypeChar("a")

	m.Reset("xyz")
	if m.State != ReadyState {
		t.Error("state should be ReadyState after Reset")
	}
	if m.Text != "xyz" {
		t.Errorf("text should be %q after Reset, got %q", "xyz", m.Text)
	}
	if m.TypedText != "" {
		t.Error("typed text should be empty after Reset")
	}
}

func TestModelGetCurrentChar(t *testing.T) {
	m := NewModel("abc")
	if m.GetCurrentChar() != "a" {
		t.Error("current char should be 'a'")
	}

	m.Start()
	m.TypeChar("a")
	if m.GetCurrentChar() != "b" {
		t.Error("current char should be 'b' after typing 'a'")
	}
}

func TestModelGetCurrentCharComplete(t *testing.T) {
	m := NewModel("a")
	m.Start()
	m.TypeChar("a")
	if m.GetCurrentChar() != "" {
		t.Error("current char should be empty when text is complete")
	}
}

func TestModelCanType(t *testing.T) {
	m := NewModel("ab")
	if m.CanType() {
		t.Error("should not be able to type in ReadyState")
	}

	m.Start()
	if !m.CanType() {
		t.Error("should be able to type in TypingState")
	}

	m.TypeChar("a")
	m.TypeChar("b")
	if m.CanType() {
		t.Error("should not be able to type when complete")
	}
}

func TestModelSetDimensions(t *testing.T) {
	m := NewModel("test")
	m.SetDimensions(120, 40)

	w, h := m.GetDimensions()
	if w != 120 || h != 40 {
		t.Errorf("expected 120x40, got %dx%d", w, h)
	}
}
