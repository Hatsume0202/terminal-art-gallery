package ascii

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Loader handles loading ASCII art from the filesystem.
type Loader struct {
	baseDir string
}

// NewLoader creates a new Loader rooted at the given base directory.
func NewLoader(baseDir string) *Loader {
	return &Loader{baseDir: baseDir}
}

// LoadFile loads a single ASCII art file and returns an Artwork.
// The filename (without extension) becomes the ID.
// The parent directory name becomes the category.
func (l *Loader) LoadFile(path string) (*Artwork, error) {
	fullPath := filepath.Join(l.baseDir, path)

	data, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", path, err)
	}

	content := string(data)
	if content == "" {
		return nil, fmt.Errorf("empty file: %s", path)
	}

	// Derive metadata from path
	category := filepath.Base(filepath.Dir(path))
	filename := filepath.Base(path)
	id := strings.TrimSuffix(filename, filepath.Ext(filename))
	title := strings.Title(strings.ReplaceAll(id, "_", " "))

	// Parse front matter if present (lines starting with #)
	author := "Unknown"
	var description string
	var tags []string

	lines := strings.Split(content, "\n")
	contentStart := 0
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "# @author ") {
			author = strings.TrimPrefix(trimmed, "# @author ")
			contentStart = i + 1
		} else if strings.HasPrefix(trimmed, "# @tag ") {
			tags = append(tags, strings.TrimPrefix(trimmed, "# @tag "))
			contentStart = i + 1
		} else if strings.HasPrefix(trimmed, "# @desc ") {
			description = strings.TrimPrefix(trimmed, "# @desc ")
			contentStart = i + 1
		} else if strings.HasPrefix(trimmed, "#") {
			contentStart = i + 1
		} else {
			break
		}
	}

	// Get content after metadata
	artContent := strings.Join(lines[contentStart:], "\n")

	return NewArtwork(id, title, author, category, artContent, tags, description), nil
}

// LoadCategory loads all art files from a given category directory.
func (l *Loader) LoadCategory(category string) ([]*Artwork, error) {
	dirPath := filepath.Join(l.baseDir, category)

	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read category %s: %w", category, err)
	}

	var artworks []*Artwork
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !strings.HasSuffix(entry.Name(), ".txt") {
			continue
		}

		relPath := filepath.Join(category, entry.Name())
		art, err := l.LoadFile(relPath)
		if err != nil {
			// Skip files that fail to load, but log the error
			fmt.Fprintf(os.Stderr, "Warning: skipping %s: %v\n", relPath, err)
			continue
		}
		artworks = append(artworks, art)
	}

	return artworks, nil
}

// LoadAll loads all ASCII art from all category directories.
func (l *Loader) LoadAll() ([]*Artwork, error) {
	entries, err := os.ReadDir(l.baseDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read base directory %s: %w", l.baseDir, err)
	}

	var allArtworks []*Artwork
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		// Skip hidden directories and special dirs
		if strings.HasPrefix(entry.Name(), ".") || entry.Name() == "ai-generated" {
			continue
		}

		artworks, err := l.LoadCategory(entry.Name())
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: skipping category %s: %v\n", entry.Name(), err)
			continue
		}
		allArtworks = append(allArtworks, artworks...)
	}

	return allArtworks, nil
}

// ListCategories returns all category directory names.
func (l *Loader) ListCategories() ([]string, error) {
	entries, err := os.ReadDir(l.baseDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read base directory: %w", err)
	}

	var categories []string
	for _, entry := range entries {
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") {
			categories = append(categories, entry.Name())
		}
	}

	return categories, nil
}
