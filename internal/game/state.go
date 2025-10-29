package game

import "time"

// State represents the current state of the typing game
type State int

const (
	ReadyState State = iota
	TypingState
	FinishedState
)

// String returns the string representation of the state
func (s State) String() string {
	switch s {
	case ReadyState:
		return "ready"
	case TypingState:
		return "typing"
	case FinishedState:
		return "finished"
	default:
		return "unknown"
	}
}

// IsActive returns true if the game is currently being played
func (s State) IsActive() bool {
	return s == TypingState
}

// IsFinished returns true if the game has ended
func (s State) IsFinished() bool {
	return s == FinishedState
}

// CanStart returns true if the game can be started
func (s State) CanStart() bool {
	return s == ReadyState
}

// Timer tracks time during the typing session
type Timer struct {
	startTime time.Time
	endTime   time.Time
	running   bool
}

// NewTimer creates a new timer instance
func NewTimer() *Timer {
	return &Timer{
		running: false,
	}
}

// Start begins the timer
func (t *Timer) Start() {
	t.startTime = time.Now()
	t.running = true
}

// Stop stops the timer
func (t *Timer) Stop() {
	if t.running {
		t.endTime = time.Now()
		t.running = false
	}
}

// Reset resets the timer to initial state
func (t *Timer) Reset() {
	t.startTime = time.Time{}
	t.endTime = time.Time{}
	t.running = false
}

// Elapsed returns the elapsed time
func (t *Timer) Elapsed() time.Duration {
	if t.running {
		return time.Since(t.startTime)
	}
	return t.endTime.Sub(t.startTime)
}

// ElapsedSeconds returns elapsed time in seconds as float64
func (t *Timer) ElapsedSeconds() float64 {
	return t.Elapsed().Seconds()
}

// ElapsedMinutes returns elapsed time in minutes as float64
func (t *Timer) ElapsedMinutes() float64 {
	return t.Elapsed().Minutes()
}

// IsRunning returns true if the timer is currently running
func (t *Timer) IsRunning() bool {
	return t.running
}

// StartTime returns the time when the timer was started
func (t *Timer) StartTime() time.Time {
	return t.startTime
}

// EndTime returns the time when the timer was stopped
func (t *Timer) EndTime() time.Time {
	return t.endTime
}