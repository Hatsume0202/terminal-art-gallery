// Package server provides the HTTP API backend for Terminal Art Gallery.
package server

import (
	"time"
)

// ArtworkResponse is the API response model for an artwork.
type ArtworkResponse struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Author      string   `json:"author"`
	Category    string   `json:"category"`
	Content     string   `json:"content"`
	Width       int      `json:"width"`
	Height      int      `json:"height"`
	CreatedAt   string   `json:"created_at"`
	Tags        []string `json:"tags"`
	Description string   `json:"description"`
	Source      string   `json:"source"`
}

// ArtworkListResponse is the API response for listing artworks.
type ArtworkListResponse struct {
	Total     int                `json:"total"`
	Artworks  []ArtworkResponse  `json:"artworks"`
	Timestamp string             `json:"timestamp"`
}

// ArtworkCreateRequest is the request body for creating an artwork.
type ArtworkCreateRequest struct {
	Title       string   `json:"title"`
	Author      string   `json:"author"`
	Category    string   `json:"category"`
	Content     string   `json:"content"`
	Tags        []string `json:"tags"`
	Description string   `json:"description"`
}

// EncodeRequest is the request body for steganography encoding.
type EncodeRequest struct {
	Carrier string `json:"carrier"`
	Secret  string `json:"secret"`
	Method  string `json:"method"`
}

// EncodeResponse is the response for steganography encoding.
type EncodeResponse struct {
	Encoded string `json:"encoded"`
	Method  string `json:"method"`
	Size    int    `json:"size"`
}

// DecodeRequest is the request body for steganography decoding.
type DecodeRequest struct {
	Encoded string `json:"encoded"`
	Method  string `json:"method"`
}

// DecodeResponse is the response for steganography decoding.
type DecodeResponse struct {
	Secret string `json:"secret"`
	Method string `json:"method"`
}

// ErrorResponse is a standard error response.
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Details string `json:"details,omitempty"`
}

// HealthResponse is returned by the health check endpoint.
type HealthResponse struct {
	Status    string `json:"status"`
	Version   string `json:"version"`
	Timestamp string `json:"timestamp"`
	Uptime    string `json:"uptime"`
}

// ExportResponse contains export metadata.
type ExportResponse struct {
	ID        string `json:"id"`
	Format    string `json:"format"`
	Content   string `json:"content"`
	Timestamp string `json:"timestamp"`
}

var startTime = time.Now()

// uptime returns the server uptime as a string.
func uptime() string {
	return time.Since(startTime).Round(time.Second).String()
}
