package analytics

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func newTestStore(t *testing.T) (*Store, func()) {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test_analytics.db")
	store, err := NewStore(dbPath)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}
	return store, func() {
		store.Close()
		os.RemoveAll(dir)
	}
}

func sampleResult() SessionResult {
	now := time.Now()
	return SessionResult{
		Text:            "hello world",
		StartedAt:       now.Add(-10 * time.Second),
		FinishedAt:      now,
		WPM:             42.5,
		Accuracy:        91.3,
		TotalChars:      11,
		CorrectChars:    10,
		IncorrectChars:  1,
		CorrectedErrors: 0,
		DurationSec:     10.0,
	}
}

func sampleLog() *SessionLog {
	s := NewSessionLog("hello world")
	s.Start()
	// Simulate typing with one mistype
	s.RecordKeystroke(0, "h", "h", true)
	s.RecordKeystroke(1, "e", "e", true)
	s.RecordKeystroke(2, "l", "k", false) // mistype: l -> k
	s.RecordKeystroke(3, "l", "l", true)
	s.RecordKeystroke(4, "o", "o", true)
	s.Finish()
	return s
}

func TestSaveSession(t *testing.T) {
	store, cleanup := newTestStore(t)
	defer cleanup()

	id, err := store.SaveSession(sampleResult(), sampleLog())
	if err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}
	if id <= 0 {
		t.Error("session id should be positive")
	}
}

func TestSaveSessionWithoutLog(t *testing.T) {
	store, cleanup := newTestStore(t)
	defer cleanup()

	id, err := store.SaveSession(sampleResult(), nil)
	if err != nil {
		t.Fatalf("SaveSession without log failed: %v", err)
	}
	if id <= 0 {
		t.Error("session id should be positive")
	}
}

func TestGetSessionCount(t *testing.T) {
	store, cleanup := newTestStore(t)
	defer cleanup()

	count, _ := store.GetSessionCount()
	if count != 0 {
		t.Error("count should be 0 initially")
	}

	store.SaveSession(sampleResult(), sampleLog())
	store.SaveSession(sampleResult(), sampleLog())

	count, err := store.GetSessionCount()
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Errorf("expected 2 sessions, got %d", count)
	}
}

func TestGetRecentSessions(t *testing.T) {
	store, cleanup := newTestStore(t)
	defer cleanup()

	store.SaveSession(sampleResult(), sampleLog())
	store.SaveSession(sampleResult(), sampleLog())

	sessions, err := store.GetRecentSessions(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 2 {
		t.Errorf("expected 2 sessions, got %d", len(sessions))
	}
}

func TestGetRecentSessionsLimit(t *testing.T) {
	store, cleanup := newTestStore(t)
	defer cleanup()

	for i := 0; i < 5; i++ {
		store.SaveSession(sampleResult(), sampleLog())
	}

	sessions, err := store.GetRecentSessions(2)
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 2 {
		t.Errorf("expected 2 sessions with limit, got %d", len(sessions))
	}
}

func TestGetWeakChars(t *testing.T) {
	store, cleanup := newTestStore(t)
	defer cleanup()

	// Create a log with multiple mistypes on 'l'
	log := NewSessionLog("lll")
	log.Start()
	log.RecordKeystroke(0, "l", "k", false)
	log.RecordKeystroke(1, "l", "k", false)
	log.RecordKeystroke(2, "l", "l", true)
	log.Finish()

	store.SaveSession(sampleResult(), log)

	weak, err := store.GetWeakChars(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(weak) == 0 {
		t.Fatal("expected at least 1 weak char")
	}
	if weak[0].Expected != "l" {
		t.Errorf("expected weak char 'l', got %q", weak[0].Expected)
	}
	if weak[0].TotalMiss != 2 {
		t.Errorf("expected 2 misses, got %d", weak[0].TotalMiss)
	}
	if weak[0].TopWrongAs != "k" {
		t.Errorf("expected top wrong 'k', got %q", weak[0].TopWrongAs)
	}
}

func TestGetMistypePairs(t *testing.T) {
	store, cleanup := newTestStore(t)
	defer cleanup()

	log := NewSessionLog("abc")
	log.Start()
	log.RecordKeystroke(0, "a", "s", false)
	log.RecordKeystroke(1, "b", "b", true)
	log.RecordKeystroke(2, "a", "s", false) // same pair again
	log.Finish()

	store.SaveSession(sampleResult(), log)

	pairs, err := store.GetMistypePairs(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(pairs) == 0 {
		t.Fatal("expected at least 1 pair")
	}
	if pairs[0].Expected != "a" || pairs[0].Actual != "s" || pairs[0].Count != 2 {
		t.Errorf("expected a->s:2, got %s->%s:%d", pairs[0].Expected, pairs[0].Actual, pairs[0].Count)
	}
}

func TestWeakCharsAcrossMultipleSessions(t *testing.T) {
	store, cleanup := newTestStore(t)
	defer cleanup()

	// Session 1: mistype 'e' twice
	log1 := NewSessionLog("ee")
	log1.Start()
	log1.RecordKeystroke(0, "e", "r", false)
	log1.RecordKeystroke(1, "e", "w", false)
	log1.Finish()
	store.SaveSession(sampleResult(), log1)

	// Session 2: mistype 'e' once more
	log2 := NewSessionLog("e")
	log2.Start()
	log2.RecordKeystroke(0, "e", "r", false)
	log2.Finish()
	store.SaveSession(sampleResult(), log2)

	weak, err := store.GetWeakChars(1)
	if err != nil {
		t.Fatal(err)
	}
	if weak[0].Expected != "e" {
		t.Errorf("expected 'e', got %q", weak[0].Expected)
	}
	if weak[0].TotalMiss != 3 {
		t.Errorf("expected 3 total misses across sessions, got %d", weak[0].TotalMiss)
	}
	// 'r' was typed wrong 2 times, 'w' once, so top wrong should be 'r'
	if weak[0].TopWrongAs != "r" {
		t.Errorf("expected top wrong 'r', got %q", weak[0].TopWrongAs)
	}
}
