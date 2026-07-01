# 🎨 Terminal Art Gallery

> A beautiful terminal-based ASCII art gallery built with Go, Bubble Tea, and Lipgloss

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Bubble Tea](https://img.shields.io/badge/Bubble%20Tea-v0.25.0-ff69b4?style=flat)](https://github.com/charmbracelet/bubbletea)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](CONTRIBUTING.md)

Terminal Art Gallery is a sophisticated TUI (Terminal User Interface) application that brings ASCII art to your terminal. Browse a curated collection, generate new art with AI, hide secret messages with steganography, and share your creations via a REST API.

## ✨ Features

- **🎨 ASCII Art Gallery** — Browse a curated collection across multiple categories (Animals, Nature, Abstract)
- **🤖 AI Generation** — Generate unique ASCII art using OpenAI GPT or a local template engine
- **🔐 Steganography** — Hide secret messages in ASCII art using 3 different methods
- **🌐 REST API** — Serve your gallery via HTTP with full CRUD and steganography endpoints
- **🎯 Beautiful TUI** — Charmbracelet-styled interface with gradient colors and smooth navigation
- **💾 Persistent Storage** — Save generated art locally with JSON-backed storage
- **🖥️ Web Showcase** — GitHub Pages-ready frontend with terminal aesthetic

## 📸 Screenshots

<!-- Add screenshots here -->
| Gallery View | AI Generator | Steganography |
|:---:|:---:|:---:|
| ![Gallery](docs/gallery.png) | ![Generator](docs/generator.png) | ![Stego](docs/stego.png) |

## 🚀 Quick Start

### Prerequisites

- **Go 1.21+** installed
- A terminal with true color support (iTerm2, Windows Terminal, Kitty, etc.)

### Installation

```bash
# Clone the repository
git clone https://github.com/nicekwell/terminal-art-gallery.git
cd terminal-art-gallery

# Build
make build

# Run the TUI application
./bin/gallery

# Or run with go run
make run
```

### Run the API Server

```bash
make run-server
# Server starts on http://localhost:8080
```

### Optional: AI Generation

To use AI-powered generation, set your OpenAI API key:

```bash
export OPENAI_API_KEY="sk-..."
```

Without an API key, the application falls back to a local template-based generator.

## 📖 Usage

### TUI Navigation

| Key | Action |
|:---|:---|
| `←` `→` / `1-5` | Switch tabs |
| `↑` `↓` | Navigate items |
| `Enter` | Select / Generate / Encode |
| `Esc` | Go back |
| `q` / `Ctrl+C` | Quit |

### Tabs

1. **Gallery** — Browse ASCII artworks by category
2. **AI Generator** — Enter a prompt, select a style, generate art
3. **Steganography** — Encode/decode hidden messages in art
4. **Settings** — View and configure application settings
5. **Help** — View help and navigation information

### Steganography Methods

| Method | Description | Stealth |
|:---|:---|:---|
| Trailing Spaces | Hides data in line-ending spaces | ⭐ |
| Zero-Width Characters | Uses invisible Unicode chars | ⭐⭐⭐ |
| Comment Injection | Embeds base64 in comment-like lines | ⭐⭐ |

## 🏗️ Project Structure

```
terminal-art-gallery/
├── cmd/
│   ├── gallery/          # TUI application entry point
│   └── server/           # API server entry point
├── internal/
│   ├── tui/              # Bubble Tea UI components
│   ├── ascii/            # ASCII art core logic
│   ├── ai/               # AI generation module
│   ├── steganography/    # Steganography module
│   ├── server/           # HTTP API server
│   └── config/           # Configuration management
├── gallery/              # Built-in ASCII art collection
│   ├── animals/          # Cat, owl, dragon, fish
│   ├── nature/           # Tree, flower, mountain, sun
│   └── abstract/         # Spiral, wave, star
├── web/                  # GitHub Pages frontend
├── examples/             # Documentation and examples
└── Makefile              # Build automation
```

## 🔌 API Endpoints

| Method | Path | Description |
|:---|:---|:---|
| `GET` | `/api/health` | Health check |
| `GET` | `/api/artworks` | List all artworks |
| `GET` | `/api/artworks/:id` | Get artwork by ID |
| `POST` | `/api/artworks` | Upload new artwork |
| `POST` | `/api/steganography/encode` | Encode message in art |
| `POST` | `/api/steganography/decode` | Decode message from art |
| `GET` | `/api/export/:id` | Export artwork (txt/json) |

See [examples/api_usage.md](examples/api_usage.md) for detailed API documentation.

## 🛠️ Development

### Makefile Targets

```bash
make build        # Build all binaries
make run          # Run TUI application
make run-server   # Run API server
make test         # Run tests
make vet          # Run go vet
make fmt          # Format code
make clean        # Clean build artifacts
make install      # Install to GOPATH/bin
```

### Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — TUI framework
- [Bubbles](https://github.com/charmbracelet/bubbles) — TUI components
- [Lipgloss](https://github.com/charmbracelet/lipgloss) — Styling
- [go-openai](https://github.com/sashabaranov/go-openai) — OpenAI API client

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License — see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- [Charmbracelet](https://charm.sh/) for the amazing terminal UI libraries
- All ASCII artists whose work inspires this project
- The Go community for the excellent tooling

---

<p align="center">
  <b>Made with ❤️, Go, and ASCII art</b>
</p>
