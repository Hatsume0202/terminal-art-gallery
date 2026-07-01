package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Hatsume0202/terminal-art-gallery/internal/ascii"
)

// Server is the HTTP API server for Terminal Art Gallery.
type Server struct {
	httpServer *http.Server
	port       string
	store      *Store
	catalog    *ascii.Catalog
	handlers   *Handlers
}

// New creates a new Server instance.
func New(port, dataDir string, catalog *ascii.Catalog) (*Server, error) {
	store, err := NewStore(dataDir)
	if err != nil {
		return nil, fmt.Errorf("failed to create store: %w", err)
	}

	handlers := NewHandlers(store, catalog)

	mux := http.NewServeMux()

	// Register API routes
	handlers.RegisterRoutes(mux)

	// CORS middleware wrapper
	corsHandler := corsMiddleware(mux)
	// Logging middleware wrapper
	loggingHandler := loggingMiddleware(corsHandler)

	httpServer := &http.Server{
		Addr:         ":" + port,
		Handler:      loggingHandler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return &Server{
		httpServer: httpServer,
		port:       port,
		store:      store,
		catalog:    catalog,
		handlers:   handlers,
	}, nil
}

// Start begins listening and serving HTTP requests.
// It blocks until the server is stopped or an error occurs.
func (s *Server) Start() error {
	log.Printf("🎨 Terminal Art Gallery API server starting on http://localhost:%s", s.port)
	log.Printf("📋 Endpoints:")
	log.Printf("   GET  /api/health")
	log.Printf("   GET  /api/artworks")
	log.Printf("   POST /api/artworks")
	log.Printf("   GET  /api/artworks/{id}")
	log.Printf("   POST /api/steganography/encode")
	log.Printf("   POST /api/steganography/decode")
	log.Printf("   GET  /api/export/{id}")
	log.Printf("📦 %d artworks loaded", s.catalog.Count())

	return s.httpServer.ListenAndServe()
}

// Shutdown gracefully stops the server.
func (s *Server) Shutdown(ctx context.Context) error {
	log.Println("Shutting down server...")
	return s.httpServer.Shutdown(ctx)
}

// Run starts the server and handles OS signals for graceful shutdown.
func (s *Server) Run() error {
	// Channel for OS signals
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Start server in goroutine
	errCh := make(chan error, 1)
	go func() {
		if err := s.Start(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	// Wait for signal or error
	select {
	case <-quit:
		log.Println("Received shutdown signal")
	case err := <-errCh:
		return err
	}

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return s.Shutdown(ctx)
}

// corsMiddleware adds CORS headers to all responses.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Max-Age", "86400")

		// Handle preflight
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// loggingMiddleware logs HTTP requests.
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Wrap response writer to capture status code
		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(wrapped, r)

		log.Printf("%s %s → %d (%s)",
			r.Method, r.URL.Path, wrapped.statusCode,
			time.Since(start).Round(time.Millisecond))
	})
}

// responseWriter wraps http.ResponseWriter to capture the status code.
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
