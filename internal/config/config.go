package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

// Config holds the application configuration
type Config struct {
	// Game configuration
	Game GameConfig `yaml:"game" json:"game"`

	// LLM configuration
	LLM LLMConfig `yaml:"llm" json:"llm"`

	// UI configuration
	UI UIConfig `yaml:"ui" json:"ui"`

	// Logging configuration
	Logging LoggingConfig `yaml:"logging" json:"logging"`

	// File paths and directories
	Paths PathsConfig `yaml:"paths" json:"paths"`
}

// GameConfig holds game-specific configuration
type GameConfig struct {
	DefaultDifficulty string  `yaml:"default_difficulty" json:"default_difficulty"`
	AutoGenerate      bool    `yaml:"auto_generate" json:"auto_generate"`
	CacheTexts        bool    `yaml:"cache_texts" json:"cache_texts"`
	MaxTextLength     int     `yaml:"max_text_length" json:"max_text_length"`
	MinTextLength     int     `yaml:"min_text_length" json:"min_text_length"`
	Difficulties      []string `yaml:"difficulties" json:"difficulties"`
	DefaultTheme      string  `yaml:"default_theme" json:"default_theme"`
}

// LLMConfig holds LLM integration configuration
type LLMConfig struct {
	Provider     string        `yaml:"provider" json:"provider"`
	Model        string        `yaml:"model" json:"model"`
	APIKeyEnv    string        `yaml:"api_key_env" json:"api_key_env"`
	BaseURL      string        `yaml:"base_url" json:"base_url"`
	Timeout      time.Duration `yaml:"timeout" json:"timeout"`
	MaxTokens    int           `yaml:"max_tokens" json:"max_tokens"`
	Temperature  float64       `yaml:"temperature" json:"temperature"`
	TopP         float64       `yaml:"top_p" json:"top_p"`
	CacheEnabled bool          `yaml:"cache_enabled" json:"cache_enabled"`
	CacheTTL     time.Duration `yaml:"cache_ttl" json:"cache_ttl"`
}

// UIConfig holds user interface configuration
type UIConfig struct {
	Theme             string `yaml:"theme" json:"theme"`
	ShowRealtimeStats bool   `yaml:"show_realtime_stats" json:"show_realtime_stats"`
	AutoadvanceWords  bool   `yaml:"autoadvance_words" json:"autoadvance_words"`
	ShowProgressBar   bool   `yaml:"show_progress_bar" json:"show_progress_bar"`
	CompactMode       bool   `yaml:"compact_mode" json:"compact_mode"`
	AltScreen         bool   `yaml:"alt_screen" json:"alt_screen"`
	ProgressBarWidth  int    `yaml:"progress_bar_width" json:"progress_bar_width"`
	RefreshRate       int    `yaml:"refresh_rate" json:"refresh_rate"`
}

// LoggingConfig holds logging configuration
type LoggingConfig struct {
	Level      string `yaml:"level" json:"level"`
	File       string `yaml:"file" json:"file"`
	MaxSize    int    `yaml:"max_size" json:"max_size"`
	MaxBackups int    `yaml:"max_backups" json:"max_backups"`
	MaxAge     int    `yaml:"max_age" json:"max_age"`
	Compress   bool   `yaml:"compress" json:"compress"`
}

// PathsConfig holds file path configuration
type PathsConfig struct {
	ConfigDir string `yaml:"config_dir" json:"config_dir"`
	CacheDir  string `yaml:"cache_dir" json:"cache_dir"`
	LogDir    string `yaml:"log_dir" json:"log_dir"`
	DataDir   string `yaml:"data_dir" json:"data_dir"`
}

// DefaultConfig returns the default configuration
func DefaultConfig() Config {
	return Config{
		Game: GameConfig{
			DefaultDifficulty: "intermediate",
			AutoGenerate:      false,
			CacheTexts:        true,
			MaxTextLength:     500,
			MinTextLength:     50,
			Difficulties:      []string{"easy", "intermediate", "hard"},
			DefaultTheme:      "dracula",
		},
		LLM: LLMConfig{
			Provider:     "openrouter",
			Model:        "meta-llama/llama-3.2-3b-instruct:free",
			APIKeyEnv:    "OPENROUTER_API_KEY",
			BaseURL:      "https://openrouter.ai/api/v1",
			Timeout:      60 * time.Second,
			MaxTokens:    500,
			Temperature:  0.7,
			TopP:         0.9,
			CacheEnabled: true,
			CacheTTL:     24 * time.Hour,
		},
		UI: UIConfig{
			Theme:             "dracula",
			ShowRealtimeStats: true,
			AutoadvanceWords:  true,
			ShowProgressBar:   true,
			CompactMode:       false,
			AltScreen:         true,
			ProgressBarWidth:  30,
			RefreshRate:       1000, // milliseconds
		},
		Logging: LoggingConfig{
			Level:      "info",
			File:       "bubble-writer.log",
			MaxSize:    100, // MB
			MaxBackups: 3,
			MaxAge:     28, // days
			Compress:   true,
		},
		Paths: PathsConfig{
			ConfigDir: getDefaultConfigDir(),
			CacheDir:  getDefaultCacheDir(),
			LogDir:    getDefaultLogDir(),
			DataDir:   getDefaultDataDir(),
		},
	}
}

// LoadConfig loads configuration from file
func LoadConfig(configPath string) (Config, error) {
	config := DefaultConfig()

	if configPath == "" {
		configPath = getDefaultConfigPath()
	}

	// Try to load from file
	if data, err := os.ReadFile(configPath); err == nil {
		if err := yaml.Unmarshal(data, &config); err != nil {
			return config, fmt.Errorf("failed to parse config file: %w", err)
		}
	}

	// Override with environment variables
	config = config.overrideWithEnvVars()

	return config, nil
}

// SaveConfig saves configuration to file
func (c *Config) SaveConfig(configPath string) error {
	if configPath == "" {
		configPath = getDefaultConfigPath()
	}

	// Ensure directory exists
	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// overrideWithEnvVars overrides configuration with environment variables
func (c Config) overrideWithEnvVars() Config {
	// LLM configuration
	// Note: API key is accessed directly via GetAPIKey() method, no need to override here

	if provider := os.Getenv("BUBBLE_WRITER_LLM_PROVIDER"); provider != "" {
		c.LLM.Provider = provider
	}

	if model := os.Getenv("BUBBLE_WRITER_LLM_MODEL"); model != "" {
		c.LLM.Model = model
	}

	if baseURL := os.Getenv("BUBBLE_WRITER_LLM_BASE_URL"); baseURL != "" {
		c.LLM.BaseURL = baseURL
	}

	// UI configuration
	if theme := os.Getenv("BUBBLE_WRITER_THEME"); theme != "" {
		c.UI.Theme = theme
	}

	// Game configuration
	if difficulty := os.Getenv("BUBBLE_WRITER_DIFFICULTY"); difficulty != "" {
		c.Game.DefaultDifficulty = difficulty
	}

	// Logging configuration
	if level := os.Getenv("BUBBLE_WRITER_LOG_LEVEL"); level != "" {
		c.Logging.Level = level
	}

	return c
}

// Validate validates the configuration
func (c Config) Validate() error {
	// Validate game configuration
	if c.Game.MaxTextLength <= c.Game.MinTextLength {
		return fmt.Errorf("max_text_length must be greater than min_text_length")
	}

	if c.Game.MinTextLength < 10 {
		return fmt.Errorf("min_text_length must be at least 10")
	}

	// Validate LLM configuration
	if c.LLM.Timeout <= 0 {
		return fmt.Errorf("LLM timeout must be positive")
	}

	if c.LLM.MaxTokens <= 0 {
		return fmt.Errorf("LLM max_tokens must be positive")
	}

	if c.LLM.Temperature < 0 || c.LLM.Temperature > 2 {
		return fmt.Errorf("LLM temperature must be between 0 and 2")
	}

	// Validate UI configuration
	if c.UI.RefreshRate < 100 {
		return fmt.Errorf("UI refresh rate must be at least 100ms")
	}

	if c.UI.ProgressBarWidth < 10 {
		return fmt.Errorf("progress bar width must be at least 10")
	}

	return nil
}

// GetAPIKey returns the API key from environment variable
func (c *Config) GetAPIKey() string {
	return os.Getenv(c.LLM.APIKeyEnv)
}

// HasAPIKey returns true if API key is configured
func (c *Config) HasAPIKey() bool {
	return c.GetAPIKey() != ""
}

// GetConfigPath returns the path to the configuration file
func GetConfigPath() string {
	return getDefaultConfigPath()
}

// getDefaultConfigPath returns the default configuration file path
func getDefaultConfigPath() string {
	configDir := getDefaultConfigDir()
	return filepath.Join(configDir, "config.yaml")
}

// getDefaultConfigDir returns the default configuration directory
func getDefaultConfigDir() string {
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".config", "bubble-writer")
	}
	return ".bubble-writer"
}

// getDefaultCacheDir returns the default cache directory
func getDefaultCacheDir() string {
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".cache", "bubble-writer")
	}
	return ".cache"
}

// getDefaultLogDir returns the default log directory
func getDefaultLogDir() string {
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".local", "share", "bubble-writer", "logs")
	}
	return "logs"
}

// getDefaultDataDir returns the default data directory
func getDefaultDataDir() string {
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".local", "share", "bubble-writer")
	}
	return "data"
}

// EnsureDirectories creates all necessary directories
func (c *Config) EnsureDirectories() error {
	dirs := []string{
		c.Paths.ConfigDir,
		c.Paths.CacheDir,
		c.Paths.LogDir,
		c.Paths.DataDir,
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	return nil
}