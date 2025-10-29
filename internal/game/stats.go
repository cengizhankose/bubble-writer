package game

import (
	"math"
)

// Stats represents typing statistics
type Stats struct {
	WPM             float64 `json:"wpm"`
	Accuracy        float64 `json:"accuracy"`
	TotalChars      int     `json:"total_chars"`
	CorrectChars    int     `json:"correct_chars"`
	IncorrectChars  int     `json:"incorrect_chars"`
	CorrectedErrors int     `json:"corrected_errors"`
	Duration        float64 `json:"duration_seconds"`
}

// NewStats creates a new Stats instance
func NewStats() Stats {
	return Stats{}
}

// Calculate calculates WPM and accuracy based on game data
func (s *Stats) Calculate(correctChars, incorrectChars, totalChars int, durationMinutes float64) {
	s.CorrectChars = correctChars
	s.IncorrectChars = incorrectChars
	s.TotalChars = totalChars
	s.Duration = durationMinutes * 60 // Convert to seconds

	// Calculate WPM: (correct characters / 5) / minutes
	if durationMinutes > 0 {
		s.WPM = float64(correctChars) / 5.0 / durationMinutes
	} else {
		s.WPM = 0
	}

	// Calculate accuracy
	totalTyped := correctChars + incorrectChars
	if totalTyped > 0 {
		s.Accuracy = float64(correctChars) / float64(totalTyped) * 100
	} else {
		s.Accuracy = 0
	}
}

// Reset resets all statistics to zero
func (s *Stats) Reset() {
	s.WPM = 0
	s.Accuracy = 0
	s.TotalChars = 0
	s.CorrectChars = 0
	s.IncorrectChars = 0
	s.CorrectedErrors = 0
	s.Duration = 0
}

// AddCorrect increments the correct characters count
func (s *Stats) AddCorrect() {
	s.CorrectChars++
}

// AddIncorrect increments the incorrect characters count
func (s *Stats) AddIncorrect() {
	s.IncorrectChars++
}

// RemoveCorrect decrements the correct characters count (for backspace)
func (s *Stats) RemoveCorrect() {
	if s.CorrectChars > 0 {
		s.CorrectChars--
	}
}

// RemoveIncorrect decrements the incorrect characters count (for backspace)
func (s *Stats) RemoveIncorrect() {
	if s.IncorrectChars > 0 {
		s.IncorrectChars--
		s.CorrectedErrors++ // Track that an error was corrected
	}
}

// SetTotalChars sets the total characters count
func (s *Stats) SetTotalChars(total int) {
	s.TotalChars = total
}

// GetWPM returns the words per minute
func (s Stats) GetWPM() float64 {
	return math.Round(s.WPM*10) / 10 // Round to 1 decimal place
}

// GetAccuracy returns the accuracy percentage
func (s Stats) GetAccuracy() float64 {
	return math.Round(s.Accuracy*10) / 10 // Round to 1 decimal place
}

// GetTotalTyped returns the total number of typed characters
func (s Stats) GetTotalTyped() int {
	return s.CorrectChars + s.IncorrectChars
}

// GetCorrectedErrors returns the number of corrected errors
func (s Stats) GetCorrectedErrors() int {
	return s.CorrectedErrors
}

// GetTotalErrors returns the total number of errors (including corrected ones)
func (s Stats) GetTotalErrors() int {
	return s.IncorrectChars + s.CorrectedErrors
}

// GetErrorRate returns the error rate as a percentage
func (s Stats) GetErrorRate() float64 {
	total := s.GetTotalTyped()
	if total > 0 {
		return math.Round(float64(s.IncorrectChars)/float64(total)*1000) / 10
	}
	return 0
}

// IsComplete returns true if all characters have been typed
func (s Stats) IsComplete() bool {
	return s.CorrectChars+s.IncorrectChars >= s.TotalChars && s.TotalChars > 0
}

// GetPerformance returns a performance rating based on WPM and accuracy
func (s Stats) GetPerformance() string {
	if s.WPM >= 60 && s.Accuracy >= 95 {
		return "Excellent"
	} else if s.WPM >= 40 && s.Accuracy >= 90 {
		return "Good"
	} else if s.WPM >= 25 && s.Accuracy >= 80 {
		return "Fair"
	} else {
		return "Needs Practice"
	}
}