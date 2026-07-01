package steganography

import (
	"encoding/base64"
	"fmt"
	"strings"
)

// Encoder handles encoding secret messages into ASCII art.
type Encoder struct {
	method Method
}

// NewEncoder creates a new Encoder with the specified method.
func NewEncoder(method Method) *Encoder {
	return &Encoder{method: method}
}

// Encode hides a secret message within the carrier art.
func (e *Encoder) Encode(carrier, secret string) (string, error) {
	if secret == "" {
		return "", fmt.Errorf("secret message cannot be empty")
	}
	if carrier == "" {
		return "", fmt.Errorf("carrier art cannot be empty")
	}

	return e.method.Encode(carrier, secret)
}

// Zero-width characters used by ZeroWidthMethod.
// U+200B = Zero Width Space (bit 0)
// U+200C = Zero Width Non-Joiner (bit 1)
// U+200D = Zero Width Joiner (separator)
const (
	zwSpace   = "​"
	zwNonJoin = "‌"
	zwJoin    = "‍"
)

// --- TrailingSpacesMethod implementation ---

// Encode implements the trailing spaces encoding for TrailingSpacesMethod.
func (m *TrailingSpacesMethod) Encode(carrier, secret string) (string, error) {
	// Convert secret to binary representation
	binary := textToBinary(secret)

	lines := strings.Split(carrier, "\n")
	if len(lines) < len(binary)*2 {
		// Need at least 2 lines per bit (for reliability)
		return "", fmt.Errorf("carrier art too small: need at least %d lines, have %d",
			len(binary)*2, len(lines))
	}

	var encoded strings.Builder
	bitIdx := 0

	for i, line := range lines {
		encoded.WriteString(strings.TrimRight(line, " "))

		if bitIdx < len(binary) && i%2 == 0 {
			// Encode one bit per every other line
			if binary[bitIdx] == '1' {
				encoded.WriteString(" ")
			}
			// For '0', add no space (already trimmed)
			bitIdx++
		}

		if i < len(lines)-1 {
			encoded.WriteString("\n")
		}
	}

	// Add separator line with 2 trailing spaces
	encoded.WriteString("\n  ")

	return encoded.String(), nil
}

// --- ZeroWidthMethod implementation ---

// Encode implements the zero-width character encoding for ZeroWidthMethod.
func (m *ZeroWidthMethod) Encode(carrier, secret string) (string, error) {
	binary := textToBinary(secret)

	lines := strings.Split(carrier, "\n")
	if len(lines) == 0 {
		return "", fmt.Errorf("carrier art is empty")
	}

	var encoded strings.Builder

	for i, line := range lines {
		if len(line) == 0 {
			if i < len(lines)-1 {
				encoded.WriteString("\n")
			}
			continue
		}

		// Insert zero-width characters between visible characters
		runes := []rune(line)
		bitIdx := 0

		for j, r := range runes {
			encoded.WriteRune(r)

			// Insert a zero-width bit between characters
			if bitIdx < len(binary) && j < len(runes)-1 {
				if binary[bitIdx] == '0' {
					encoded.WriteString(zwSpace)
				} else {
					encoded.WriteString(zwNonJoin)
				}
				bitIdx++
			}
		}

		if i < len(lines)-1 {
			encoded.WriteString("\n")
		}
	}

	// Add separator marker
	encoded.WriteString(zwJoin)

	return encoded.String(), nil
}

// --- CommentInjectionMethod implementation ---

const commentPrefix = "# ~~~ "
const commentSuffix = " ~~~ #"

// Encode implements the comment injection encoding for CommentInjectionMethod.
func (m *CommentInjectionMethod) Encode(carrier, secret string) (string, error) {
	// Base64 encode the secret
	encoded := base64.StdEncoding.EncodeToString([]byte(secret))

	// Create the comment line
	commentLine := fmt.Sprintf("%s%s%s", commentPrefix, encoded, commentSuffix)

	// Insert the comment line near the middle of the art
	lines := strings.Split(carrier, "\n")
	middle := len(lines) / 2

	var result strings.Builder
	for i, line := range lines {
		if i == middle {
			result.WriteString(commentLine)
			result.WriteString("\n")
		}
		result.WriteString(line)
		if i < len(lines)-1 {
			result.WriteString("\n")
		}
	}

	// If art is very short, just append
	if len(lines) <= 1 {
		result.WriteString("\n")
		result.WriteString(commentLine)
	}

	return result.String(), nil
}

// textToBinary converts a string to its binary representation.
// Each character is represented as 8 bits.
func textToBinary(text string) string {
	var binary strings.Builder
	for _, b := range []byte(text) {
		binary.WriteString(fmt.Sprintf("%08b", b))
	}
	return binary.String()
}
