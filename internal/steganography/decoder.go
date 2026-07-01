package steganography

import (
	"encoding/base64"
	"fmt"
	"strings"
)

// Decoder handles extracting secret messages from encoded ASCII art.
type Decoder struct {
	method Method
}

// NewDecoder creates a new Decoder with the specified method.
func NewDecoder(method Method) *Decoder {
	return &Decoder{method: method}
}

// Decode extracts a hidden message from encoded art.
func (d *Decoder) Decode(encoded string) (string, error) {
	if encoded == "" {
		return "", fmt.Errorf("encoded art cannot be empty")
	}

	return d.method.Decode(encoded)
}

// --- TrailingSpacesMethod implementation ---

// Decode implements the trailing spaces decoding for TrailingSpacesMethod.
func (m *TrailingSpacesMethod) Decode(encoded string) (string, error) {
	lines := strings.Split(encoded, "\n")
	var binary strings.Builder

	for i, line := range lines {
		// Check for separator (line ending with 2+ spaces)
		if strings.HasSuffix(line, "  ") {
			break
		}

		if i%2 == 1 {
			continue // Skip every other line
		}

		// Check trailing space
		if strings.HasSuffix(line, " ") {
			binary.WriteString("1")
		} else {
			binary.WriteString("0")
		}
	}

	if binary.Len() == 0 {
		return "", fmt.Errorf("no hidden message found")
	}

	return binaryToText(binary.String())
}

// --- ZeroWidthMethod implementation ---

// Decode implements the zero-width character decoding for ZeroWidthMethod.
func (m *ZeroWidthMethod) Decode(encoded string) (string, error) {
	var binary strings.Builder
	foundSeparator := false

	for _, r := range encoded {
		switch string(r) {
		case zwSpace:
			if foundSeparator {
				continue
			}
			binary.WriteString("0")
		case zwNonJoin:
			if foundSeparator {
				continue
			}
			binary.WriteString("1")
		case zwJoin:
			foundSeparator = true
		}
	}

	if binary.Len() == 0 {
		return "", fmt.Errorf("no hidden message found")
	}

	return binaryToText(binary.String())
}

// --- CommentInjectionMethod implementation ---

// Decode implements the comment injection decoding for CommentInjectionMethod.
func (m *CommentInjectionMethod) Decode(encoded string) (string, error) {
	lines := strings.Split(encoded, "\n")

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Look for the comment pattern
		if strings.HasPrefix(trimmed, commentPrefix) && strings.HasSuffix(trimmed, commentSuffix) {
			// Extract the base64 content
			inner := strings.TrimPrefix(trimmed, commentPrefix)
			inner = strings.TrimSuffix(inner, commentSuffix)
			inner = strings.TrimSpace(inner)

			// Decode base64
			decoded, err := base64.StdEncoding.DecodeString(inner)
			if err != nil {
				return "", fmt.Errorf("failed to decode base64: %w", err)
			}

			return string(decoded), nil
		}
	}

	return "", fmt.Errorf("no hidden comment found")
}

// binaryToText converts a binary string back to text.
// Expects binary to be a multiple of 8 bits.
func binaryToText(binary string) (string, error) {
	// Pad to multiple of 8
	for len(binary)%8 != 0 {
		binary = "0" + binary
	}

	if len(binary) == 0 {
		return "", nil
	}

	var result []byte
	for i := 0; i < len(binary); i += 8 {
		var b byte
		for j := 0; j < 8; j++ {
			b = b << 1
			if i+j < len(binary) && binary[i+j] == '1' {
				b |= 1
			}
		}
		result = append(result, b)
	}

	return string(result), nil
}
