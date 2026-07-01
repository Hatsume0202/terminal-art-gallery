// Package ai provides AI-powered ASCII art generation.
// It defines a common interface and supports multiple backends
// including OpenAI and a local template-based fallback.
package ai

import (
	"fmt"

	"github.com/Hatsume0202/terminal-art-gallery/internal/ascii"
)

// Generator is the interface for ASCII art generation.
// Implementations may use AI services or local algorithms.
type Generator interface {
	// Generate creates ASCII art from a text prompt and style.
	Generate(prompt, style string) (*ascii.Artwork, error)
	// Name returns the generator's name for display.
	Name() string
}

// Style represents a predefined art generation style.
type Style struct {
	ID          string
	Name        string
	Description string
	PromptHint  string
}

// AvailableStyles returns the list of supported art styles.
func AvailableStyles() []Style {
	return []Style{
		{
			ID:          "cute",
			Name:        "Cute",
			Description: "Adorable, rounded, kawaii-style ASCII art",
			PromptHint:  "Make it cute and adorable with rounded shapes. Use characters like . o O ~ * ♥",
		},
		{
			ID:          "epic",
			Name:        "Epic",
			Description: "Grand, dramatic, large-scale ASCII art",
			PromptHint:  "Make it grand and dramatic. Use bold lines and large-scale composition. Use characters like # @ % &",
		},
		{
			ID:          "minimal",
			Name:        "Minimal",
			Description: "Clean, simple, minimalist line art",
			PromptHint:  "Keep it minimal and clean. Use sparse lines and negative space. Use characters like - | / \\ +",
		},
		{
			ID:          "abstract",
			Name:        "Abstract",
			Description: "Geometric, experimental abstract patterns",
			PromptHint:  "Create abstract geometric patterns. Use repeating characters and mathematical structures.",
		},
		{
			ID:          "retro",
			Name:        "Retro",
			Description: "Old-school BBS/ANSI style art",
			PromptHint:  "Create old-school BBS-style art with block characters. Use characters like █ ▓ ▒ ░",
		},
		{
			ID:          "detailed",
			Name:        "Detailed",
			Description: "Highly detailed, intricate ASCII art",
			PromptHint:  "Make it highly detailed and intricate. Use varied characters for shading: . , - ~ : ; = ! * # $ @",
		},
	}
}

// FindStyle returns the style with the given ID, or an error if not found.
func FindStyle(id string) (Style, error) {
	for _, s := range AvailableStyles() {
		if s.ID == id {
			return s, nil
		}
	}
	return Style{}, fmt.Errorf("unknown style: %s", id)
}

// NewGenerator creates the appropriate generator based on configuration.
// If an OpenAI API key is available, it returns an OpenAI generator.
// Otherwise, it returns a local template-based generator.
func NewGenerator(apiKey, endpoint string) Generator {
	if apiKey != "" {
		return NewOpenAIGenerator(apiKey, endpoint)
	}
	return NewLocalGenerator()
}
