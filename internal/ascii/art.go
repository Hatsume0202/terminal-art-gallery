// Package ascii provides the core data structures and operations for ASCII art.
package ascii

import (
	"strings"
	"time"
)

// Artwork represents a single ASCII art piece with its metadata.
type Artwork struct {
	// ID is a unique identifier for the artwork.
	ID string `json:"id"`
	// Title is the display name of the artwork.
	Title string `json:"title"`
	// Author is the creator of the artwork.
	Author string `json:"author"`
	// Category groups similar artworks (animals, nature, abstract, etc.).
	Category string `json:"category"`
	// Content is the raw ASCII art text.
	Content string `json:"content"`
	// Width is the maximum line width in characters.
	Width int `json:"width"`
	// Height is the number of lines.
	Height int `json:"height"`
	// CreatedAt is when the artwork was created or imported.
	CreatedAt time.Time `json:"created_at"`
	// Tags are searchable keywords for the artwork.
	Tags []string `json:"tags"`
	// Description is a short explanation of the artwork.
	Description string `json:"description"`
	// Source indicates where the art came from (builtin, ai-generated, user).
	Source string `json:"source"`
}

// NewArtwork creates a new Artwork with computed dimensions.
func NewArtwork(id, title, author, category, content string, tags []string, description string) *Artwork {
	lines := strings.Split(content, "\n")
	width := 0
	for _, line := range lines {
		// Strip ANSI escape codes for width calculation
		clean := stripANSI(line)
		if len(clean) > width {
			width = len(clean)
		}
	}
	height := len(lines)

	return &Artwork{
		ID:          id,
		Title:       title,
		Author:      author,
		Category:    category,
		Content:     content,
		Width:       width,
		Height:      height,
		CreatedAt:   time.Now(),
		Tags:        tags,
		Description: description,
		Source:      "builtin",
	}
}

// Lines returns the artwork content split into lines.
func (a *Artwork) Lines() []string {
	return strings.Split(a.Content, "\n")
}

// Preview returns a truncated version of the content for thumbnail display.
// It returns at most maxLines lines, each truncated to maxWidth characters.
func (a *Artwork) Preview(maxLines, maxWidth int) string {
	lines := a.Lines()
	if len(lines) > maxLines {
		lines = lines[:maxLines]
	}

	var preview strings.Builder
	for _, line := range lines {
		clean := stripANSI(line)
		if len(clean) > maxWidth {
			preview.WriteString(clean[:maxWidth])
		} else {
			preview.WriteString(clean)
		}
		preview.WriteString("\n")
	}

	return strings.TrimRight(preview.String(), "\n")
}

// MatchesFilter returns true if the artwork matches the given filter criteria.
func (a *Artwork) MatchesFilter(category string, tag string) bool {
	if category != "" && category != "all" && a.Category != category {
		return false
	}
	if tag != "" {
		found := false
		for _, t := range a.Tags {
			if strings.EqualFold(t, tag) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// stripANSI removes ANSI escape sequences from a string.
func stripANSI(s string) string {
	var result strings.Builder
	inEscape := false
	for i := 0; i < len(s); i++ {
		if s[i] == '\x1b' {
			inEscape = true
			continue
		}
		if inEscape {
			if (s[i] >= 'A' && s[i] <= 'Z') || (s[i] >= 'a' && s[i] <= 'z') {
				inEscape = false
			}
			continue
		}
		result.WriteByte(s[i])
	}
	return result.String()
}
