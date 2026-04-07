package game

import "testing"

func TestNewTextProvider(t *testing.T) {
	tp := NewTextProvider()
	if tp.GetTextCount() == 0 {
		t.Error("default provider should have texts")
	}
}

func TestNewTextProviderWithTexts(t *testing.T) {
	texts := []string{"one", "two", "three"}
	tp := NewTextProviderWithTexts(texts)
	if tp.GetTextCount() != 3 {
		t.Errorf("expected 3 texts, got %d", tp.GetTextCount())
	}
}

func TestGetRandomText(t *testing.T) {
	tp := NewTextProvider()
	text := tp.GetRandomText()
	if text == "" {
		t.Error("GetRandomText should return non-empty string")
	}
}

func TestGetRandomTextEmpty(t *testing.T) {
	tp := NewTextProviderWithTexts([]string{})
	text := tp.GetRandomText()
	if text != "" {
		t.Error("GetRandomText on empty provider should return empty string")
	}
}

func TestGetRandomTextTracksUsed(t *testing.T) {
	tp := NewTextProviderWithTexts([]string{"a", "b"})
	tp.GetRandomText()
	if len(tp.UsedTexts) != 1 {
		t.Errorf("expected 1 used text, got %d", len(tp.UsedTexts))
	}
}

func TestGetRandomTextResetsWhenAllUsed(t *testing.T) {
	tp := NewTextProviderWithTexts([]string{"a", "b"})
	tp.GetRandomText()
	tp.GetRandomText()
	// All used, next call should reset
	text := tp.GetRandomText()
	if text == "" {
		t.Error("should still return text after resetting used list")
	}
}

func TestGetTextByIndex(t *testing.T) {
	tp := NewTextProviderWithTexts([]string{"a", "b", "c"})

	text, ok := tp.GetTextByIndex(1)
	if !ok || text != "b" {
		t.Errorf("expected 'b', got %q (ok=%v)", text, ok)
	}

	_, ok = tp.GetTextByIndex(10)
	if ok {
		t.Error("out-of-bounds index should return false")
	}

	_, ok = tp.GetTextByIndex(-1)
	if ok {
		t.Error("negative index should return false")
	}
}

func TestAddText(t *testing.T) {
	tp := NewTextProviderWithTexts([]string{"a"})
	tp.AddText("b")
	if tp.GetTextCount() != 2 {
		t.Errorf("expected 2 texts, got %d", tp.GetTextCount())
	}
}

func TestRemoveText(t *testing.T) {
	tp := NewTextProviderWithTexts([]string{"a", "b", "c"})

	ok := tp.RemoveText(1)
	if !ok {
		t.Error("RemoveText should return true for valid index")
	}
	if tp.GetTextCount() != 2 {
		t.Errorf("expected 2 texts, got %d", tp.GetTextCount())
	}

	ok = tp.RemoveText(10)
	if ok {
		t.Error("RemoveText should return false for invalid index")
	}
}

func TestResetUsedTexts(t *testing.T) {
	tp := NewTextProviderWithTexts([]string{"a", "b"})
	tp.GetRandomText()
	tp.ResetUsedTexts()
	if len(tp.UsedTexts) != 0 {
		t.Error("UsedTexts should be empty after reset")
	}
}

func TestGetTextInfo(t *testing.T) {
	info := GetTextInfo("The quick brown fox jumps over the lazy dog")
	if info.WordCount != 9 {
		t.Errorf("expected 9 words, got %d", info.WordCount)
	}
	if info.CharCount != 43 {
		t.Errorf("expected 43 chars, got %d", info.CharCount)
	}
}

func TestTextDifficultyString(t *testing.T) {
	tests := []struct {
		d        TextDifficulty
		expected string
	}{
		{EasyDifficulty, "easy"},
		{MediumDifficulty, "medium"},
		{HardDifficulty, "hard"},
		{TextDifficulty(99), "unknown"},
	}

	for _, tt := range tests {
		if got := tt.d.String(); got != tt.expected {
			t.Errorf("TextDifficulty(%d).String() = %q, want %q", tt.d, got, tt.expected)
		}
	}
}
