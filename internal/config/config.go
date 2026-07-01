// Package config provides configuration management for the Terminal Art Gallery.
// It handles loading settings from environment variables and providing defaults.
package config

import (
	"os"
	"path/filepath"
)

// Config holds all configuration for the application.
type Config struct {
	// GalleryDir is the path to the built-in ASCII art collection.
	GalleryDir string
	// AIGeneratedDir is where AI-generated art is saved.
	AIGeneratedDir string
	// DataDir is the directory for persistent data storage.
	DataDir string
	// ServerPort is the port for the HTTP API server.
	ServerPort string
	// OpenAIKey is the API key for OpenAI (optional).
	OpenAIKey string
	// OpenAIEndpoint is the custom endpoint for OpenAI-compatible APIs.
	OpenAIEndpoint string
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		GalleryDir:     "gallery",
		AIGeneratedDir: "gallery/ai-generated",
		DataDir:        "data",
		ServerPort:     "8080",
		OpenAIKey:      os.Getenv("OPENAI_API_KEY"),
		OpenAIEndpoint: "",
	}
}

// Load reads configuration from environment variables and merges with defaults.
func Load() *Config {
	cfg := DefaultConfig()

	if v := os.Getenv("GALLERY_DIR"); v != "" {
		cfg.GalleryDir = v
	}
	if v := os.Getenv("AI_GENERATED_DIR"); v != "" {
		cfg.AIGeneratedDir = v
	}
	if v := os.Getenv("DATA_DIR"); v != "" {
		cfg.DataDir = v
	}
	if v := os.Getenv("SERVER_PORT"); v != "" {
		cfg.ServerPort = v
	}
	if v := os.Getenv("OPENAI_API_KEY"); v != "" {
		cfg.OpenAIKey = v
	}
	if v := os.Getenv("OPENAI_ENDPOINT"); v != "" {
		cfg.OpenAIEndpoint = v
	}

	return cfg
}

// HasOpenAI returns true if an OpenAI API key is configured.
func (c *Config) HasOpenAI() bool {
	return c.OpenAIKey != ""
}

// EnsureDirs creates all required directories if they don't exist.
func (c *Config) EnsureDirs() error {
	dirs := []string{
		c.GalleryDir,
		c.AIGeneratedDir,
		c.DataDir,
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0755); err != nil {
			return err
		}
	}
	return nil
}

// ResolvePath returns an absolute path relative to the gallery directory.
func (c *Config) ResolvePath(rel string) string {
	return filepath.Join(c.GalleryDir, rel)
}
