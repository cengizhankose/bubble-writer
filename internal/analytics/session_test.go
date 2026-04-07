package analytics

import "testing"

func TestNewSessionLog(t *testing.T) {
	s := NewSessionLog("hello")
	if s.Text != "hello" {
		t.Errorf("expected text 'hello', got %q", s.Text)
	}
	if len(s.Keystrokes) != 0 {
		t.Error("keystrokes should be empty initially")
	}
}

func TestRecordKeystroke(t *testing.T) {
	s := NewSessionLog("abc")
	s.Start()

	s.RecordKeystroke(0, "a", "a", true)
	s.RecordKeystroke(1, "b", "x", false)
	s.RecordKeystroke(2, "c", "c", true)

	if len(s.Keystrokes) != 3 {
		t.Fatalf("expected 3 keystrokes, got %d", len(s.Keystrokes))
	}

	if s.Keystrokes[1].IsCorrect {
		t.Error("keystroke 1 should be incorrect")
	}
	if s.Keystrokes[1].Expected != "b" || s.Keystrokes[1].Actual != "x" {
		t.Error("keystroke 1 should have expected='b', actual='x'")
	}
}

func TestRecordBackspace(t *testing.T) {
	s := NewSessionLog("abc")
	s.Start()

	s.RecordKeystroke(0, "a", "x", false)
	s.RecordBackspace(0, "a", "x", false)

	if len(s.Keystrokes) != 2 {
		t.Fatalf("expected 2 keystrokes, got %d", len(s.Keystrokes))
	}
	if !s.Keystrokes[1].IsBackspace {
		t.Error("second keystroke should be a backspace")
	}
}

func TestMistypedPairs(t *testing.T) {
	s := NewSessionLog("aab")
	s.Start()

	s.RecordKeystroke(0, "a", "s", false)
	s.RecordKeystroke(1, "a", "s", false)
	s.RecordKeystroke(2, "b", "n", false)

	pairs := s.MistypedPairs()
	if pairs[[2]string{"a", "s"}] != 2 {
		t.Errorf("expected a->s count 2, got %d", pairs[[2]string{"a", "s"}])
	}
	if pairs[[2]string{"b", "n"}] != 1 {
		t.Errorf("expected b->n count 1, got %d", pairs[[2]string{"b", "n"}])
	}
}

func TestMistypedPairsExcludesBackspaces(t *testing.T) {
	s := NewSessionLog("ab")
	s.Start()

	s.RecordKeystroke(0, "a", "x", false)
	s.RecordBackspace(0, "a", "x", false)
	s.RecordKeystroke(0, "a", "a", true)

	pairs := s.MistypedPairs()
	// The backspace should not be counted, but the original mistype should
	if pairs[[2]string{"a", "x"}] != 1 {
		t.Errorf("expected a->x count 1, got %d", pairs[[2]string{"a", "x"}])
	}
}

func TestMistypedChars(t *testing.T) {
	s := NewSessionLog("abc")
	s.Start()

	s.RecordKeystroke(0, "a", "x", false)
	s.RecordKeystroke(1, "b", "b", true)
	s.RecordKeystroke(2, "a", "z", false)

	chars := s.MistypedChars()
	if chars["a"] != 2 {
		t.Errorf("expected 'a' mistyped 2 times, got %d", chars["a"])
	}
	if chars["b"] != 0 {
		t.Error("'b' should not be in mistyped chars")
	}
}

func TestTotalMistypes(t *testing.T) {
	s := NewSessionLog("abc")
	s.Start()

	s.RecordKeystroke(0, "a", "x", false)
	s.RecordKeystroke(1, "b", "b", true)
	s.RecordBackspace(0, "a", "x", false)
	s.RecordKeystroke(0, "a", "a", true)

	// Only 1 mistype (the initial 'x'), backspace doesn't count
	if s.TotalMistypes() != 1 {
		t.Errorf("expected 1 mistype, got %d", s.TotalMistypes())
	}
}

func TestReset(t *testing.T) {
	s := NewSessionLog("old")
	s.Start()
	s.RecordKeystroke(0, "o", "o", true)

	s.Reset("new")
	if s.Text != "new" {
		t.Errorf("expected text 'new', got %q", s.Text)
	}
	if len(s.Keystrokes) != 0 {
		t.Error("keystrokes should be empty after reset")
	}
}

func TestTimestampMS(t *testing.T) {
	s := NewSessionLog("ab")
	s.Start()
	s.RecordKeystroke(0, "a", "a", true)

	if s.Keystrokes[0].TimestampMS < 0 {
		t.Error("timestamp should be non-negative")
	}
}
