// Command server is the HTTP API backend for the Terminal Art Gallery.
// It provides REST endpoints for browsing artwork, uploading new pieces,
// and performing steganography operations.
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/Hatsume0202/terminal-art-gallery/internal/ascii"
	"github.com/Hatsume0202/terminal-art-gallery/internal/config"
	"github.com/Hatsume0202/terminal-art-gallery/internal/server"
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

	fmt.Println("🎨 Loading Terminal Art Gallery catalog...")
	if err := catalog.Load(); err != nil {
		log.Printf("Warning: Some artwork failed to load: %v", err)
	}
	fmt.Printf("📦 Loaded %d artworks from %d categories\n",
		catalog.Count(), len(catalog.Categories()))

	// Create and start the HTTP server
	srv, err := server.New(cfg.ServerPort, cfg.DataDir, catalog)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}

	// Run the server (blocks until shutdown)
	if err := srv.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Server stopped.")
}
