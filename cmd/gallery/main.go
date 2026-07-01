// Command gallery is the main Terminal User Interface application
// for the Terminal Art Gallery. It provides a beautiful interactive
// experience for browsing, generating, and manipulating ASCII art.
package main

import (
	"fmt"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Hatsume0202/terminal-art-gallery/internal/ai"
	"github.com/Hatsume0202/terminal-art-gallery/internal/ascii"
	"github.com/Hatsume0202/terminal-art-gallery/internal/config"
	"github.com/Hatsume0202/terminal-art-gallery/internal/tui"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Ensure required directories exist
	if err := cfg.EnsureDirs(); err != nil {
		log.Fatalf("Failed to create directories: %v", err)
	}

	// Initialize the ASCII art loader and catalog
	loader := ascii.NewLoader(cfg.GalleryDir)
	catalog := ascii.NewCatalog(loader)

	fmt.Println("🎨 Loading Terminal Art Gallery...")
	if err := catalog.Load(); err != nil {
		log.Printf("Warning: Some artwork failed to load: %v", err)
	}
	fmt.Printf("📦 Loaded %d artworks from %d categories\n",
		catalog.Count(), len(catalog.Categories()))

	// Initialize the AI generator
	gen := ai.NewGenerator(cfg.OpenAIKey, cfg.OpenAIEndpoint)
	fmt.Printf("🤖 AI Generator: %s\n", gen.Name())

	// Create the TUI application
	app := tui.NewAppModel(catalog, gen, cfg.ServerPort, cfg.HasOpenAI())

	// Run the Bubble Tea program
	p := tea.NewProgram(app, tea.WithAltScreen(), tea.WithMouseCellMotion())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running application: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("👋 Thanks for visiting Terminal Art Gallery!")
}
