# Steganography Demo

This guide demonstrates how to hide and extract secret messages in ASCII art using Terminal Art Gallery's steganography module.

## Methods Overview

### 1. Trailing Spaces Method

**How it works:** Encodes binary data using trailing spaces at the end of lines.

- `0 spaces` = bit 0
- `1 space` = bit 1
- `2 spaces` = end-of-message marker

**Example:**

```
Original art line:  "  /\_/\"          (no trailing space = 0)
Encoded art line:   "  /\_/\ "         (1 trailing space = 1)
Separator line:     "  "              (2 trailing spaces = end)
```

**Pros:** Simple, works everywhere
**Cons:** Fragile — some editors strip trailing whitespace

### 2. Zero-Width Characters Method

**How it works:** Inserts invisible Unicode characters between visible characters.

- `U+200B` (Zero Width Space) = bit 0
- `U+200C` (Zero Width Non-Joiner) = bit 1
- `U+200D` (Zero Width Joiner) = end marker

**Example:**

```
Visible:     "Hello"
With hidden: "H[ZWSP]e[ZWNJ]l[ZWSP]l[ZWNJ]o"
             Decodes to binary: 0101
```

**Pros:** Very stealthy, invisible when rendered
**Cons:** Visible in some text editors that show hidden chars

### 3. Comment Injection Method

**How it works:** Inserts a comment-like line containing base64-encoded data.

**Format:** `# ~~~ <base64-data> ~~~ #`

**Example:**

```
Original art:
  /\_/\
 ( o.o )
  > ^ <

With hidden message "hello":
  /\_/\
 ( o.o )
# ~~~ aGVsbG8= ~~~ #
  > ^ <
```

**Pros:** Resistant to whitespace trimming
**Cons:** Adds visible lines to the artwork

## Using the API

### Encode a Message

```bash
curl -X POST http://localhost:8080/api/steganography/encode \
  -H "Content-Type: application/json" \
  -d '{
    "carrier": "  /\\_/\\\n ( o.o )\n  > ^ <",
    "secret": "meet me at midnight",
    "method": "Zero-Width Characters"
  }'
```

### Decode a Message

```bash
curl -X POST http://localhost:8080/api/steganography/decode \
  -H "Content-Type: application/json" \
  -d '{
    "encoded": "<encoded-art-here>",
    "method": "Zero-Width Characters"
  }'
```

## Using Go Code

```go
import "github.com/nicekwell/terminal-art-gallery/internal/steganography"

// Get a method
method, _ := steganography.GetMethod("Trailing Spaces")

// Encode
encoder := steganography.NewEncoder(method)
encoded, err := encoder.Encode(carrierArt, "my secret message")

// Decode
decoder := steganography.NewDecoder(method)
secret, err := decoder.Decode(encoded)
```

## Tips

1. Choose the method based on your needs:
   - **Quick & simple:** Trailing Spaces
   - **Maximum stealth:** Zero-Width Characters
   - **Editor-safe:** Comment Injection

2. For longer messages, use Comment Injection (it's not limited by line count)

3. The TUI provides real-time preview during encoding
