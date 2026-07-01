# API Usage Guide

The Terminal Art Gallery REST API provides endpoints for browsing, uploading, and manipulating ASCII art.

## Base URL

```
http://localhost:8080
```

## Endpoints

### Health Check

```bash
GET /api/health
```

**Response:**
```json
{
  "status": "ok",
  "version": "1.0.0",
  "timestamp": "2024-01-01T00:00:00Z",
  "uptime": "2h34m12s"
}
```

---

### List Artworks

```bash
GET /api/artworks
```

**Query Parameters:**
- `category` — Filter by category (e.g., `animals`, `nature`, `abstract`)
- `tag` — Filter by tag

**Example:**
```bash
curl http://localhost:8080/api/artworks?category=animals
```

**Response:**
```json
{
  "total": 4,
  "artworks": [
    {
      "id": "cat",
      "title": "Cute Cat",
      "author": "Terminal Art Gallery",
      "category": "animals",
      "content": "  /\\_/\\\n ( o.o )\n  > ^ <\n  meow!",
      "width": 12,
      "height": 4,
      "created_at": "2024-01-01T00:00:00Z",
      "tags": ["animal", "cute"],
      "description": "A cute sitting cat",
      "source": "builtin"
    }
  ],
  "timestamp": "2024-01-01T00:00:00Z"
}
```

---

### Get Artwork by ID

```bash
GET /api/artworks/:id
```

**Example:**
```bash
curl http://localhost:8080/api/artworks/cat
```

---

### Create Artwork

```bash
POST /api/artworks
```

**Request Body:**
```json
{
  "title": "My Art",
  "author": "Me",
  "category": "user",
  "content": "  ***\n *****\n  ***",
  "tags": ["custom"],
  "description": "My first artwork"
}
```

**Example:**
```bash
curl -X POST http://localhost:8080/api/artworks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "My Art",
    "author": "Me",
    "category": "user",
    "content": "  ***\n *****\n  ***",
    "tags": ["custom"]
  }'
```

---

### Steganography Encode

```bash
POST /api/steganography/encode
```

**Request Body:**
```json
{
  "carrier": "  /\\_/\\\n ( o.o )\n  > ^ <",
  "secret": "hidden message",
  "method": "Trailing Spaces"
}
```

Available methods: `Trailing Spaces`, `Zero-Width Characters`, `Comment Injection`

**Response:**
```json
{
  "encoded": "...",
  "method": "Trailing Spaces",
  "size": 256
}
```

---

### Steganography Decode

```bash
POST /api/steganography/decode
```

**Request Body:**
```json
{
  "encoded": "<encoded-ascii-art>",
  "method": "Trailing Spaces"
}
```

**Response:**
```json
{
  "secret": "hidden message",
  "method": "Trailing Spaces"
}
```

---

### Export Artwork

```bash
GET /api/export/:id
```

**Query Parameters:**
- `format` — `txt` (default) or `json`

**Example:**
```bash
# Export as plain text
curl http://localhost:8080/api/export/cat?format=txt

# Export as JSON
curl http://localhost:8080/api/export/cat?format=json
```

## Error Responses

All errors follow this format:

```json
{
  "error": "artwork not found",
  "code": 404
}
```

HTTP status codes:
- `200` — Success
- `201` — Created
- `400` — Bad Request
- `404` — Not Found
- `405` — Method Not Allowed
- `409` — Conflict
- `500` — Internal Server Error

## Rate Limiting

The API does not currently enforce rate limiting. For production use, consider adding a reverse proxy with rate limiting (e.g., nginx, Caddy).

## CORS

CORS is enabled for all origins by default. This allows the web frontend to call the API from any domain.

## Configuration

| Variable | Default | Description |
|:---|:---|:---|
| `SERVER_PORT` | `8080` | Port to listen on |
| `OPENAI_API_KEY` | — | OpenAI API key for AI generation |
| `GALLERY_DIR` | `gallery/` | Path to ASCII art collection |
| `DATA_DIR` | `data/` | Path for persistent storage |
