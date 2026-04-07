package game

import "testing"

func TestNewStats(t *testing.T) {
	s := NewStats()
	if s.WPM != 0 || s.Accuracy != 0 || s.TotalChars != 0 {
		t.Error("NewStats should initialize all fields to zero")
	}
}

func TestStatsCalculate(t *testing.T) {
	s := NewStats()

	// 50 correct, 5 incorrect, 100 total, 1 minute
	s.Calculate(50, 5, 100, 1.0)

	// WPM = 50/5/1 = 10
	if s.GetWPM() != 10.0 {
		t.Errorf("expected WPM 10.0, got %.1f", s.GetWPM())
	}

	// Accuracy = 50/(50+5)*100 = 90.9%
	expected := 90.9
	if s.GetAccuracy() != expected {
		t.Errorf("expected accuracy %.1f, got %.1f", expected, s.GetAccuracy())
	}
}

func TestStatsCalculateZeroDuration(t *testing.T) {
	s := NewStats()
	s.Calculate(10, 0, 10, 0)
	if s.WPM != 0 {
		t.Error("WPM should be 0 with zero duration")
	}
}

func TestStatsCalculateZeroTyped(t *testing.T) {
	s := NewStats()
	s.Calculate(0, 0, 100, 1.0)
	if s.Accuracy != 0 {
		t.Error("Accuracy should be 0 with zero typed characters")
	}
}

func TestStatsAddRemoveCorrect(t *testing.T) {
	s := NewStats()
	s.AddCorrect()
	s.AddCorrect()
	s.AddCorrect()
	if s.CorrectChars != 3 {
		t.Errorf("expected 3 correct, got %d", s.CorrectChars)
	}

	s.RemoveCorrect()
	if s.CorrectChars != 2 {
		t.Errorf("expected 2 correct after remove, got %d", s.CorrectChars)
	}

	// Should not go below zero
	s.RemoveCorrect()
	s.RemoveCorrect()
	s.RemoveCorrect()
	if s.CorrectChars != 0 {
		t.Errorf("correct chars should not go below 0, got %d", s.CorrectChars)
	}
}

func TestStatsAddRemoveIncorrect(t *testing.T) {
	s := NewStats()
	s.AddIncorrect()
	s.AddIncorrect()
	if s.IncorrectChars != 2 {
		t.Errorf("expected 2 incorrect, got %d", s.IncorrectChars)
	}

	s.RemoveIncorrect()
	if s.IncorrectChars != 1 {
		t.Errorf("expected 1 incorrect after remove, got %d", s.IncorrectChars)
	}
	if s.CorrectedErrors != 1 {
		t.Errorf("expected 1 corrected error, got %d", s.CorrectedErrors)
	}
}

func TestStatsReset(t *testing.T) {
	s := NewStats()
	s.AddCorrect()
	s.AddIncorrect()
	s.Calculate(1, 1, 10, 1.0)

	s.Reset()
	if s.WPM != 0 || s.Accuracy != 0 || s.CorrectChars != 0 || s.IncorrectChars != 0 || s.TotalChars != 0 {
		t.Error("Reset should zero all fields")
	}
}

func TestStatsGetTotalTyped(t *testing.T) {
	s := NewStats()
	s.CorrectChars = 10
	s.IncorrectChars = 3
	if s.GetTotalTyped() != 13 {
		t.Errorf("expected 13 total typed, got %d", s.GetTotalTyped())
	}
}

func TestStatsGetPerformance(t *testing.T) {
	tests := []struct {
		wpm      float64
		accuracy float64
		expected string
	}{
		{65, 96, "Excellent"},
		{45, 92, "Good"},
		{30, 85, "Fair"},
		{15, 70, "Needs Practice"},
	}

	for _, tt := range tests {
		s := Stats{WPM: tt.wpm, Accuracy: tt.accuracy}
		if got := s.GetPerformance(); got != tt.expected {
			t.Errorf("WPM=%.0f Acc=%.0f: expected %q, got %q", tt.wpm, tt.accuracy, tt.expected, got)
		}
	}
}

func TestStatsIsComplete(t *testing.T) {
	s := Stats{CorrectChars: 8, IncorrectChars: 2, TotalChars: 10}
	if !s.IsComplete() {
		t.Error("should be complete when typed >= total")
	}

	s = Stats{CorrectChars: 5, IncorrectChars: 2, TotalChars: 10}
	if s.IsComplete() {
		t.Error("should not be complete when typed < total")
	}
}

func TestStatsGetErrorRate(t *testing.T) {
	s := Stats{CorrectChars: 90, IncorrectChars: 10}
	rate := s.GetErrorRate()
	if rate != 10.0 {
		t.Errorf("expected 10.0%% error rate, got %.1f%%", rate)
	}
}
