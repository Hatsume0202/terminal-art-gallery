// Package steganography provides methods for hiding secret messages
// within ASCII art using various techniques.
package steganography

import (
	"fmt"
	"strings"
)

// Method represents a steganographic encoding/decoding technique.
type Method interface {
	// Name returns the human-readable name of the method.
	Name() string
	// Description explains how the method works.
	Description() string
	// Encode hides a secret message within carrier ASCII art.
	Encode(carrier, secret string) (string, error)
	// Decode extracts a hidden message from encoded ASCII art.
	Decode(encoded string) (string, error)
}

// AllMethods returns all available steganographic methods.
func AllMethods() []Method {
	return []Method{
		&TrailingSpacesMethod{},
		&ZeroWidthMethod{},
		&CommentInjectionMethod{},
	}
}

// GetMethod returns a method by its name.
func GetMethod(name string) (Method, error) {
	for _, m := range AllMethods() {
		if strings.EqualFold(m.Name(), name) {
			return m, nil
		}
	}
	return nil, fmt.Errorf("unknown method: %s", name)
}

// TrailingSpacesMethod hides data in trailing whitespace.
//
// Encoding scheme:
//   - 0 spaces at end of line = bit 0
//   - 1 space at end of line = bit 1
//   - 2 spaces at end of line = separator (end of message)
//
// This is the simplest method and works with most text renderers,
// though it may be stripped by some editors.
type TrailingSpacesMethod struct{}

func (m *TrailingSpacesMethod) Name() string {
	return "Trailing Spaces"
}

func (m *TrailingSpacesMethod) Description() string {
	return "Hides data in trailing spaces at the end of lines. " +
		"Uses 0 spaces for bit 0, 1 space for bit 1, and 2 spaces as message separator. " +
		"Simple but may be stripped by some text editors."
}

// EncodeForLine encodes a single bit into a line.
func (m *TrailingSpacesMethod) encodeBit(bit byte) int {
	if bit == 0 {
		return 0
	}
	return 1
}

// ZeroWidthMethod hides data using zero-width Unicode characters.
//
// Characters used:
//   - U+200B (Zero Width Space) = bit 0
//   - U+200C (Zero Width Non-Joiner) = bit 1
//   - U+200D (Zero Width Joiner) = end of message marker
//
// These characters are invisible when rendered, making this method
// very stealthy. However, they may be visible in some text editors
// that show hidden characters.
type ZeroWidthMethod struct{}

func (m *ZeroWidthMethod) Name() string {
	return "Zero-Width Characters"
}

func (m *ZeroWidthMethod) Description() string {
	return "Hides data using invisible zero-width Unicode characters " +
		"(U+200B for 0, U+200C for 1, U+200D as separator). " +
		"Very stealthy as characters are invisible when rendered."
}

// CommentInjectionMethod hides data in comment-like lines.
//
// This method injects lines that look like comments or metadata
// but actually contain the encoded message. The lines use a special
// prefix pattern that can be detected during decoding.
//
// Encoding format:
//
//	# ~~~ <base64-encoded-message> ~~~ #
//
// This method is resistant to whitespace trimming but adds visible
// lines to the artwork. Best used in art styles that already have
// comment or annotation lines.
type CommentInjectionMethod struct{}

func (m *CommentInjectionMethod) Name() string {
	return "Comment Injection"
}

func (m *CommentInjectionMethod) Description() string {
	return "Hides data in comment-like lines within the ASCII art. " +
		"Uses a special prefix pattern that looks like metadata. " +
		"Resistant to whitespace trimming but adds visible lines."
}
