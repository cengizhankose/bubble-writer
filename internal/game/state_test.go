package game

import (
	"testing"
	"time"
)

func TestStateString(t *testing.T) {
	tests := []struct {
		state    State
		expected string
	}{
		{ReadyState, "ready"},
		{TypingState, "typing"},
		{FinishedState, "finished"},
		{State(99), "unknown"},
	}

	for _, tt := range tests {
		if got := tt.state.String(); got != tt.expected {
			t.Errorf("State(%d).String() = %q, want %q", tt.state, got, tt.expected)
		}
	}
}

func TestStateIsActive(t *testing.T) {
	if ReadyState.IsActive() {
		t.Error("ReadyState should not be active")
	}
	if !TypingState.IsActive() {
		t.Error("TypingState should be active")
	}
	if FinishedState.IsActive() {
		t.Error("FinishedState should not be active")
	}
}

func TestStateIsFinished(t *testing.T) {
	if ReadyState.IsFinished() {
		t.Error("ReadyState should not be finished")
	}
	if !FinishedState.IsFinished() {
		t.Error("FinishedState should be finished")
	}
}

func TestStateCanStart(t *testing.T) {
	if !ReadyState.CanStart() {
		t.Error("ReadyState should be startable")
	}
	if TypingState.CanStart() {
		t.Error("TypingState should not be startable")
	}
}

func TestTimerStartStop(t *testing.T) {
	timer := NewTimer()
	if timer.IsRunning() {
		t.Error("new timer should not be running")
	}

	timer.Start()
	if !timer.IsRunning() {
		t.Error("timer should be running after Start")
	}

	time.Sleep(10 * time.Millisecond)
	timer.Stop()
	if timer.IsRunning() {
		t.Error("timer should not be running after Stop")
	}

	elapsed := timer.Elapsed()
	if elapsed < 10*time.Millisecond {
		t.Error("elapsed time should be at least 10ms")
	}
}

func TestTimerReset(t *testing.T) {
	timer := NewTimer()
	timer.Start()
	time.Sleep(10 * time.Millisecond)
	timer.Stop()

	timer.Reset()
	if timer.IsRunning() {
		t.Error("timer should not be running after Reset")
	}
	if timer.Elapsed() != 0 {
		t.Error("elapsed should be 0 after Reset")
	}
}

func TestTimerElapsedWhileRunning(t *testing.T) {
	timer := NewTimer()
	timer.Start()
	time.Sleep(10 * time.Millisecond)

	elapsed := timer.Elapsed()
	if elapsed < 10*time.Millisecond {
		t.Error("elapsed should reflect time while running")
	}
}
