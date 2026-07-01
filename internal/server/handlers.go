package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/Hatsume0202/terminal-art-gallery/internal/ascii"
	"github.com/Hatsume0202/terminal-art-gallery/internal/steganography"
)

// Handlers contains the HTTP handler functions for the API.
type Handlers struct {
	store     *Store
	catalog   *ascii.Catalog
}

// NewHandlers creates a new Handlers instance.
func NewHandlers(store *Store, catalog *ascii.Catalog) *Handlers {
	return &Handlers{
		store:   store,
		catalog: catalog,
	}
}

// RegisterRoutes registers all API routes on the given mux.
func (h *Handlers) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/health", h.handleHealth)
	mux.HandleFunc("/api/artworks", h.handleArtworks)
	mux.HandleFunc("/api/artworks/", h.handleArtworkByID)
	mux.HandleFunc("/api/steganography/encode", h.handleEncode)
	mux.HandleFunc("/api/steganography/decode", h.handleDecode)
	mux.HandleFunc("/api/export/", h.handleExport)
}

// handleHealth returns server health information.
func (h *Handlers) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	writeJSON(w, http.StatusOK, HealthResponse{
		Status:    "ok",
		Version:   "1.0.0",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Uptime:    uptime(),
	})
}

// handleArtworks handles listing and creating artworks.
func (h *Handlers) handleArtworks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.listArtworks(w, r)
	case http.MethodPost:
		h.createArtwork(w, r)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// handleArtworkByID handles single artwork operations.
func (h *Handlers) handleArtworkByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	// Extract ID from path: /api/artworks/{id}
	id := strings.TrimPrefix(r.URL.Path, "/api/artworks/")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing artwork ID")
		return
	}

	art, ok := h.store.Get(id)
	if !ok {
		// Try catalog
		art, ok = h.catalog.Get(id)
		if !ok {
			writeError(w, http.StatusNotFound, "artwork not found")
			return
		}
	}

	writeJSON(w, http.StatusOK, toArtworkResponse(art))
}

// listArtworks returns all artworks, optionally filtered.
func (h *Handlers) listArtworks(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")
	tag := r.URL.Query().Get("tag")

	// Get from both catalog and store
	catalogArts := h.catalog.Filter(category, tag, "")
	storeArts := h.store.GetAll()

	all := make([]ArtworkResponse, 0, len(catalogArts)+len(storeArts))
	for _, art := range catalogArts {
		all = append(all, toArtworkResponse(art))
	}
	for _, art := range storeArts {
		if category != "" && category != "all" && art.Category != category {
			continue
		}
		all = append(all, toArtworkResponse(art))
	}

	writeJSON(w, http.StatusOK, ArtworkListResponse{
		Total:     len(all),
		Artworks:  all,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})
}

// createArtwork creates a new artwork from the request body.
func (h *Handlers) createArtwork(w http.ResponseWriter, r *http.Request) {
	var req ArtworkCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Content == "" {
		writeError(w, http.StatusBadRequest, "content is required")
		return
	}
	if req.Category == "" {
		req.Category = "user"
	}

	id := fmt.Sprintf("upload-%d", time.Now().UnixNano())

	art := ascii.NewArtwork(
		id,
		req.Title,
		req.Author,
		req.Category,
		req.Content,
		req.Tags,
		req.Description,
	)
	art.Source = "user"

	if err := h.store.Add(art); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, toArtworkResponse(art))
}

// handleEncode handles steganography encoding requests.
func (h *Handlers) handleEncode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req EncodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Carrier == "" || req.Secret == "" {
		writeError(w, http.StatusBadRequest, "carrier and secret are required")
		return
	}

	method, err := steganography.GetMethod(req.Method)
	if err != nil {
		methods := steganography.AllMethods()
		names := make([]string, len(methods))
		for i, m := range methods {
			names[i] = m.Name()
		}
		writeError(w, http.StatusBadRequest, fmt.Sprintf(
			"unknown method '%s'. Available: %s", req.Method, strings.Join(names, ", ")))
		return
	}

	encoder := steganography.NewEncoder(method)
	encoded, err := encoder.Encode(req.Carrier, req.Secret)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, EncodeResponse{
		Encoded: encoded,
		Method:  method.Name(),
		Size:    len(encoded),
	})
}

// handleDecode handles steganography decoding requests.
func (h *Handlers) handleDecode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req DecodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Encoded == "" {
		writeError(w, http.StatusBadRequest, "encoded art is required")
		return
	}

	method, err := steganography.GetMethod(req.Method)
	if err != nil {
		methods := steganography.AllMethods()
		names := make([]string, len(methods))
		for i, m := range methods {
			names[i] = m.Name()
		}
		writeError(w, http.StatusBadRequest, fmt.Sprintf(
			"unknown method '%s'. Available: %s", req.Method, strings.Join(names, ", ")))
		return
	}

	decoder := steganography.NewDecoder(method)
	secret, err := decoder.Decode(req.Encoded)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, DecodeResponse{
		Secret: secret,
		Method: method.Name(),
	})
}

// handleExport exports an artwork in the requested format.
func (h *Handlers) handleExport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/api/export/")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing artwork ID")
		return
	}

	art, ok := h.store.Get(id)
	if !ok {
		art, ok = h.catalog.Get(id)
		if !ok {
			writeError(w, http.StatusNotFound, "artwork not found")
			return
		}
	}

	format := r.URL.Query().Get("format")
	if format == "" {
		format = "txt"
	}

	switch format {
	case "json":
		writeJSON(w, http.StatusOK, toArtworkResponse(art))
	case "txt":
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Content-Disposition",
			fmt.Sprintf(`attachment; filename="%s.txt"`, art.ID))
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(art.Content))
	default:
		writeError(w, http.StatusBadRequest, "unsupported format: "+format)
	}
}

// --- Helper functions ---

// writeJSON writes a JSON response.
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// writeError writes a JSON error response.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, ErrorResponse{
		Error: message,
		Code:  status,
	})
}

// toArtworkResponse converts an ascii.Artwork to an API response.
func toArtworkResponse(art *ascii.Artwork) ArtworkResponse {
	return ArtworkResponse{
		ID:          art.ID,
		Title:       art.Title,
		Author:      art.Author,
		Category:    art.Category,
		Content:     art.Content,
		Width:       art.Width,
		Height:      art.Height,
		CreatedAt:   art.CreatedAt.Format(time.RFC3339),
		Tags:        art.Tags,
		Description: art.Description,
		Source:      art.Source,
	}
}
