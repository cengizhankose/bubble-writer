package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/cengizhankose/bubble-writer/internal/app"
	"github.com/cengizhankose/bubble-writer/internal/config"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/joho/godotenv"
)

// Version information
var (
	Version   = "dev"
	Commit    = "unknown"
	BuildDate = "unknown"
)

func main() {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		// .env file not found or not readable, continue with system environment variables
		log.Printf("Note: .env file not found or not readable: %v", err)
	}

	// Parse command line flags
	var (
		configPath = flag.String("config", "", "Path to configuration file")
		theme      = flag.String("theme", "", "Override theme setting")
		version    = flag.Bool("version", false, "Show version information")
		help       = flag.Bool("help", false, "Show help information")
	)
	flag.Parse()

	// Show version information
	if *version {
		fmt.Printf("Bubble Writer %s\n", Version)
		fmt.Printf("Commit: %s\n", Commit)
		fmt.Printf("Built: %s\n", BuildDate)
		os.Exit(0)
	}

	// Show help information
	if *help {
		showHelp()
		os.Exit(0)
	}

	// Load configuration
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		log.Fatalf("Invalid configuration: %v", err)
	}

	// Ensure directories exist
	if err := cfg.EnsureDirectories(); err != nil {
		log.Fatalf("Failed to create directories: %v", err)
	}

	// Override theme if specified
	if *theme != "" {
		cfg.UI.Theme = *theme
	}

	// Create application
	app := app.NewApp(&cfg)

	if !app.IsInitialized() {
		log.Fatal("Failed to initialize application")
	}

	// Set up program options
	opts := []tea.ProgramOption{}
	if cfg.UI.AltScreen {
		opts = append(opts, tea.WithAltScreen())
	}

	// Create and run the program
	p := tea.NewProgram(app, opts...)

	if _, err := p.Run(); err != nil {
		log.Fatalf("Error running program: %v", err)
	}
}

// showHelp displays help information
func showHelp() {
	fmt.Printf(`Bubble Writer - A Typing Practice Game

USAGE:
    bubble-writer [OPTIONS]

OPTIONS:
    -config <path>    Path to configuration file (default: ~/.config/bubble-writer/config.yaml)
    -theme <name>     Override theme setting (available: dracula, light, cyberpunk, monochrome)
    -version          Show version information
    -help             Show this help message

ENVIRONMENT VARIABLES:
    BUBBLE_WRITER_THEME            Override theme setting
    BUBBLE_WRITER_LOG_LEVEL        Set logging level (debug, info, warn, error)
    BUBBLE_WRITER_DIFFICULTY       Set default difficulty (easy, intermediate, hard)
    OPENROUTER_API_KEY             OpenRouter API key for text generation

CONFIGURATION:
    The application uses YAML configuration files. The default location is:
    ~/.config/bubble-writer/config.yaml

    A sample configuration file is included in the configs/ directory.

THEMES:
    Available themes:
    - dracula     Dark theme with purple accents (default)
    - light       Light theme with blue accents
    - cyberpunk   Neon theme with bright colors
    - monochrome  Simple black and white theme

GAME CONTROLS:
    Ready State:
        ENTER or SPACE    Start typing
        A                 Generate AI text (if LLM is enabled)
        ESC               Quit application

    Typing State:
        Type characters    Type the displayed text
        BACKSPACE          Delete last character
        ESC                Quit application

    Finished State:
        ENTER or R         Retry with same text
        N                  Try new text
        ESC                Quit application

EXAMPLES:
    bubble-writer                           # Run with default settings
    bubble-writer -theme light              # Run with light theme
    bubble-writer -config custom.yaml      # Run with custom config

For more information, visit: https://github.com/cengizhankose/bubble-writer
`)
}