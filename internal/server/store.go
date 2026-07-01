package server

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/Hatsume0202/terminal-art-gallery/internal/ascii"
)

// Store provides persistent storage for artworks.
// It uses an in-memory map backed by a JSON file on disk.
type Store struct {
	mu       sync.RWMutex
	artworks map[string]*ascii.Artwork
	dataDir  string
	filePath string
}

// NewStore creates a new Store with the given data directory.
func NewStore(dataDir string) (*Store, error) {
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	s := &Store{
		artworks: make(map[string]*ascii.Artwork),
		dataDir:  dataDir,
		filePath: filepath.Join(dataDir, "artworks.json"),
	}

	// Load existing data if available
	if err := s.load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("failed to load store: %w", err)
	}

	return s, nil
}

// GetAll returns all artworks.
func (s *Store) GetAll() []*ascii.Artwork {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*ascii.Artwork, 0, len(s.artworks))
	for _, art := range s.artworks {
		result = append(result, art)
	}
	return result
}

// Get returns a single artwork by ID.
func (s *Store) Get(id string) (*ascii.Artwork, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	art, ok := s.artworks[id]
	return art, ok
}

// Add adds a new artwork to the store.
func (s *Store) Add(art *ascii.Artwork) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check for duplicate
	if _, exists := s.artworks[art.ID]; exists {
		return fmt.Errorf("artwork with ID %s already exists", art.ID)
	}

	s.artworks[art.ID] = art
	return s.save()
}

// Delete removes an artwork by ID.
func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.artworks[id]; !exists {
		return fmt.Errorf("artwork with ID %s not found", id)
	}

	delete(s.artworks, id)
	return s.save()
}

// Count returns the total number of artworks.
func (s *Store) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.artworks)
}

// load reads the store from disk.
func (s *Store) load() error {
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		return err
	}

	var artworks map[string]*ascii.Artwork
	if err := json.Unmarshal(data, &artworks); err != nil {
		return fmt.Errorf("failed to parse store file: %w", err)
	}

	s.artworks = artworks
	return nil
}

// save writes the store to disk.
func (s *Store) save() error {
	data, err := json.MarshalIndent(s.artworks, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal store: %w", err)
	}

	return os.WriteFile(s.filePath, data, 0644)
}
