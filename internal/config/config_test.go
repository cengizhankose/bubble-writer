package config

import (
	"os"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Game.DefaultDifficulty != "intermediate" {
		t.Errorf("expected default difficulty 'intermediate', got %q", cfg.Game.DefaultDifficulty)
	}
	if cfg.LLM.Provider != "openrouter" {
		t.Errorf("expected LLM provider 'openrouter', got %q", cfg.LLM.Provider)
	}
	if cfg.UI.Theme != "dracula" {
		t.Errorf("expected theme 'dracula', got %q", cfg.UI.Theme)
	}
	if !cfg.UI.AltScreen {
		t.Error("alt screen should be enabled by default")
	}
}

func TestValidateValidConfig(t *testing.T) {
	cfg := DefaultConfig()
	if err := cfg.Validate(); err != nil {
		t.Errorf("default config should be valid: %v", err)
	}
}

func TestValidateInvalidMaxTextLength(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Game.MaxTextLength = 10
	cfg.Game.MinTextLength = 50
	if err := cfg.Validate(); err == nil {
		t.Error("should fail when max < min text length")
	}
}

func TestValidateInvalidMinTextLength(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Game.MinTextLength = 5
	if err := cfg.Validate(); err == nil {
		t.Error("should fail when min text length < 10")
	}
}

func TestValidateInvalidTemperature(t *testing.T) {
	cfg := DefaultConfig()
	cfg.LLM.Temperature = 3.0
	if err := cfg.Validate(); err == nil {
		t.Error("should fail when temperature > 2")
	}
}

func TestValidateInvalidRefreshRate(t *testing.T) {
	cfg := DefaultConfig()
	cfg.UI.RefreshRate = 50
	if err := cfg.Validate(); err == nil {
		t.Error("should fail when refresh rate < 100")
	}
}

func TestOverrideWithEnvVars(t *testing.T) {
	cfg := DefaultConfig()

	os.Setenv("BUBBLE_WRITER_THEME", "light")
	defer os.Unsetenv("BUBBLE_WRITER_THEME")

	os.Setenv("BUBBLE_WRITER_DIFFICULTY", "hard")
	defer os.Unsetenv("BUBBLE_WRITER_DIFFICULTY")

	cfg = cfg.overrideWithEnvVars()

	if cfg.UI.Theme != "light" {
		t.Errorf("expected theme 'light', got %q", cfg.UI.Theme)
	}
	if cfg.Game.DefaultDifficulty != "hard" {
		t.Errorf("expected difficulty 'hard', got %q", cfg.Game.DefaultDifficulty)
	}
}

func TestGetAPIKey(t *testing.T) {
	cfg := DefaultConfig()

	os.Setenv("OPENROUTER_API_KEY", "test-key-123")
	defer os.Unsetenv("OPENROUTER_API_KEY")

	if cfg.GetAPIKey() != "test-key-123" {
		t.Errorf("expected 'test-key-123', got %q", cfg.GetAPIKey())
	}
}

func TestHasAPIKey(t *testing.T) {
	cfg := DefaultConfig()

	os.Unsetenv("OPENROUTER_API_KEY")
	if cfg.HasAPIKey() {
		t.Error("should not have API key when env var is unset")
	}

	os.Setenv("OPENROUTER_API_KEY", "key")
	defer os.Unsetenv("OPENROUTER_API_KEY")
	if !cfg.HasAPIKey() {
		t.Error("should have API key when env var is set")
	}
}

func TestLoadConfigNonExistent(t *testing.T) {
	cfg, err := LoadConfig("/nonexistent/path/config.yaml")
	if err != nil {
		t.Errorf("should not error on missing config file: %v", err)
	}
	// Should return defaults
	if cfg.Game.DefaultDifficulty != "intermediate" {
		t.Error("should return default config when file not found")
	}
}
