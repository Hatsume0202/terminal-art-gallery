package ascii

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// Catalog manages the collection of all ASCII artworks.
type Catalog struct {
	mu        sync.RWMutex
	artworks  map[string]*Artwork
	categories []string
	loader    *Loader
}

// NewCatalog creates a new Catalog with the given loader.
func NewCatalog(loader *Loader) *Catalog {
	return &Catalog{
		artworks: make(map[string]*Artwork),
		loader:   loader,
	}
}

// Load populates the catalog by loading all artworks from disk.
func (c *Catalog) Load() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	artworks, err := c.loader.LoadAll()
	if err != nil {
		return fmt.Errorf("failed to load artworks: %w", err)
	}

	c.artworks = make(map[string]*Artwork)
	for _, art := range artworks {
		c.artworks[art.ID] = art
	}

	categories, err := c.loader.ListCategories()
	if err != nil {
		return fmt.Errorf("failed to list categories: %w", err)
	}
	c.categories = categories

	return nil
}

// Get returns an artwork by ID.
func (c *Catalog) Get(id string) (*Artwork, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	art, ok := c.artworks[id]
	return art, ok
}

// GetAll returns all artworks in the catalog.
func (c *Catalog) GetAll() []*Artwork {
	c.mu.RLock()
	defer c.mu.RUnlock()

	result := make([]*Artwork, 0, len(c.artworks))
	for _, art := range c.artworks {
		result = append(result, art)
	}
	return result
}

// GetByCategory returns all artworks in a given category.
func (c *Catalog) GetByCategory(category string) []*Artwork {
	c.mu.RLock()
	defer c.mu.RUnlock()

	var result []*Artwork
	for _, art := range c.artworks {
		if art.Category == category {
			result = append(result, art)
		}
	}
	return result
}

// Filter returns artworks matching the given criteria.
func (c *Catalog) Filter(category, tag, search string) []*Artwork {
	c.mu.RLock()
	defer c.mu.RUnlock()

	var result []*Artwork
	for _, art := range c.artworks {
		if !art.MatchesFilter(category, tag) {
			continue
		}
		if search != "" {
			searchLower := strings.ToLower(search)
			if !strings.Contains(strings.ToLower(art.Title), searchLower) &&
				!strings.Contains(strings.ToLower(art.Description), searchLower) {
				continue
			}
		}
		result = append(result, art)
	}

	// Sort by category then title
	sort.Slice(result, func(i, j int) bool {
		if result[i].Category != result[j].Category {
			return result[i].Category < result[j].Category
		}
		return result[i].Title < result[j].Title
	})

	return result
}

// Add adds a new artwork to the catalog and saves it to disk.
func (c *Catalog) Add(art *Artwork) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.artworks[art.ID] = art

	// Save to disk
	return c.saveArtwork(art)
}

// Categories returns all known category names.
func (c *Catalog) Categories() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	result := make([]string, len(c.categories))
	copy(result, c.categories)
	sort.Strings(result)
	return result
}

// Count returns the total number of artworks.
func (c *Catalog) Count() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.artworks)
}

// saveArtwork writes a single artwork to a file in the gallery directory.
func (c *Catalog) saveArtwork(art *Artwork) error {
	dir := filepath.Join(c.loader.baseDir, art.Category)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create category directory: %w", err)
	}

	// Build content with front matter
	var sb strings.Builder
	if art.Author != "" && art.Author != "Unknown" {
		sb.WriteString(fmt.Sprintf("# @author %s\n", art.Author))
	}
	for _, tag := range art.Tags {
		sb.WriteString(fmt.Sprintf("# @tag %s\n", tag))
	}
	if art.Description != "" {
		sb.WriteString(fmt.Sprintf("# @desc %s\n", art.Description))
	}
	if sb.Len() > 0 {
		sb.WriteString("\n")
	}
	sb.WriteString(art.Content)

	filePath := filepath.Join(dir, art.ID+".txt")
	return os.WriteFile(filePath, []byte(sb.String()), 0644)
}

// ExportJSON exports the entire catalog as JSON.
func (c *Catalog) ExportJSON(path string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	data, err := json.MarshalIndent(c.artworks, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal catalog: %w", err)
	}

	return os.WriteFile(path, data, 0644)
}
