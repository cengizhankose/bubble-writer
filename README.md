# Bubble Writer

A modern, feature-rich typing practice game built with Bubble Tea and Go.

## Features

- 🎮 **Real-time Typing Practice**: Type sample texts with immediate visual feedback
- 📊 **Detailed Statistics**: WPM, accuracy, and performance metrics
- 🎨 **Multiple Themes**: Dracula, Light, Cyberpunk, and Monochrome themes
- ⚙️ **Configurable Settings**: YAML-based configuration system
- 🔧 **Modular Architecture**: Clean, maintainable codebase with separation of concerns
- 🧪 **Well-Structured**: Component-based UI and extensible design
- 🚀 **Performance Optimized**: Efficient rendering and state management

## Quick Start

### Installation

```bash
# Clone the repository
git clone https://github.com/cengizhankose/bubble-writer.git
cd bubble-writer

# Build the application
go build -o bubble-writer ./cmd/bubble-writer

# Run the application
./bubble-writer
```

### Basic Usage

1. **Start**: Press `ENTER` or `SPACE` to begin typing
2. **Type**: Type the displayed text as accurately and quickly as possible
3. **Feedback**:
   - 🟢 Green: Correctly typed characters
   - 🔴 Red: Incorrectly typed characters
   - 🔵 Blue background: Current character to type
   - 🔘 Gray: Upcoming characters
4. **Complete**: Finish the text to see your statistics
5. **Retry**: Press `ENTER` to retry or `N` for a new text

### Command Line Options

```bash
# Run with a specific theme
./bubble-writer -theme light

# Use custom configuration file
./bubble-writer -config ~/.config/bubble-writer/custom.yaml

# Show version information
./bubble-writer -version

# Show help
./bubble-writer -help
```

## Available Themes

- **dracula** (default): Dark theme with purple accents
- **light**: Light theme with blue accents
- **cyberpunk**: Neon theme with bright colors and effects
- **monochrome**: Simple black and white theme

## Configuration

The application uses YAML configuration files. The default location is `~/.config/bubble-writer/config.yaml`.

A sample configuration is included in `configs/default.yaml`:

```yaml
game:
  default_difficulty: "intermediate"
  default_theme: "dracula"

ui:
  show_realtime_stats: true
  show_progress_bar: true
  alt_screen: true

llm:
  provider: "openrouter"
  model: "meta-llama/llama-3.1-8b-instruct:free"
  api_key_env: "OPENROUTER_API_KEY"
```

## Architecture

The project follows clean architecture principles with clear separation of concerns:

```
bubble-writer/
├── cmd/bubble-writer/          # Application entry point
├── internal/
│   ├── app/                    # Application orchestration
│   ├── game/                   # Game logic and state management
│   ├── ui/                     # UI components and rendering
│   ├── llm/                    # LLM integration (for future text generation)
│   └── config/                 # Configuration management
├── pkg/
│   ├── styles/                 # Reusable UI styles
│   └── utils/                  # Utility functions
├── configs/                    # Configuration files
└── docs/                       # Documentation
```

### Key Components

- **Game Package**: Core typing game logic, state management, and statistics
- **UI Package**: Component-based rendering with themes and layouts
- **Config Package**: YAML-based configuration with environment variable support
- **App Package**: Main application orchestrator handling user input and state transitions

## Game Controls

### Ready State
- `ENTER` or `SPACE`: Start typing
- `ESC`: Quit application

### Typing State
- **Type characters**: Type the displayed text
- `BACKSPACE`: Delete last character
- `ESC`: Quit application

### Finished State
- `ENTER` or `R`: Retry with same text
- `N`: Try new text
- `ESC`: Quit application

## Statistics

The application tracks and displays:

- **WPM** (Words Per Minute): Calculated as `(correct characters / 5) / minutes`
- **Accuracy**: Percentage of correctly typed characters
- **Time**: Total typing duration
- **Characters**: Total and correctly typed characters
- **Performance**: Overall rating (Excellent, Good, Fair, Needs Practice)

## Development

### Building

```bash
# Development build
go build -o bubble-writer ./cmd/bubble-writer

# Production build
go build -ldflags "-s -w" -o bubble-writer ./cmd/bubble-writer
```

### Testing

```bash
# Run tests
go test ./...

# Run tests with coverage
go test -cover ./...
```

### Project Structure

The codebase is organized into clear, maintainable packages:

- **Domain Logic**: Game rules and state management in `/internal/game`
- **Presentation**: UI components in `/internal/ui`
- **External Integration**: LLM client in `/internal/llm` (future feature)
- **Configuration**: Config management in `/internal/config`

This architecture ensures:
- ✅ Easy testing and maintenance
- ✅ Clear separation of concerns
- ✅ Extensibility for new features
- ✅ Professional development workflow

## Future Features

- 🤖 **AI-Powered Text Generation**: Dynamic text generation using OpenRouter LLM
- 🎯 **Difficulty Levels**: Adaptive difficulty based on performance
- 📝 **Custom Texts**: User-defined practice texts
- 🏆 **Achievements**: Gamification elements and goals
- 📈 **Progress Tracking**: Long-term improvement analytics
- 🌐 **Multi-language**: Support for different languages

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Acknowledgments

- Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- Styled with [Lip Gloss](https://github.com/charmbracelet/lipgloss)
- Icons and visual feedback enhanced with modern terminal capabilities

## Support

If you encounter any issues or have suggestions, please:
- Check the [documentation](./docs/)
- Open an [issue](https://github.com/cengizhankose/bubble-writer/issues)
- Join the discussion

---

**Happy Typing!** 🚀