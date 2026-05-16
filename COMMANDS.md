# API Testing Commands

This file contains examples for testing the OCI Registry Viewer API.

## Base URL

```
https://api.dhlaptop.duckdns.org/api/v1
```

## Authentication

### Login

```bash
curl -s -X POST https://api.dhlaptop.duckdns.org/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"registry": "zot.denhax.ru", "username": "admin", "password": "admin"}'
```

Response:

```json
{
  "session_id": "...",
  "username": "admin",
  "registry": "zot.denhax.ru",
  "expires_at": 1778973874
}
```

### Check Auth Status

```bash
SESSION_ID="your-session-id"
curl -s -H "X-Session-ID: $SESSION_ID" \
  https://api.dhlaptop.duckdns.org/api/v1/auth/status
```

### Logout

```bash
SESSION_ID="your-session-id"
curl -s -X POST -H "X-Session-ID: $SESSION_ID" \
  https://api.dhlaptop.duckdns.org/api/v1/auth/logout
```

---

## Registry Tree

### Get Root Tree

```bash
SESSION_ID="your-session-id"
curl -s -H "X-Session-ID: $SESSION_ID" \
  "https://api.dhlaptop.duckdns.org/api/v1/tree?page=1&page_size=20"
```

### Get Tree Children (by path)

```bash
SESSION_ID="your-session-id"
curl -s -H "X-Session-ID: $SESSION_ID" \
  "https://api.dhlaptop.duckdns.org/api/v1/tree/denhax?page=1&page_size=20"
```

---

## Artifact Information

### Get Full Artifact Info

```bash
SESSION_ID="your-session-id"
curl -s -H "X-Session-ID: $SESSION_ID" \
  "https://api.dhlaptop.duckdns.org/api/v1/artifact/kafka/4.1.1"
```

Response includes:

- `digest` - manifest digest
- `size` - total size in bytes
- `architecture` - amd64, arm64, etc.
- `os` - linux, windows, etc.
- `layer_count` - number of layers
- `layer_sizes` - array of layer sizes
- `tags` - all tags for this repository

### Get Manifest

```bash
SESSION_ID="your-session-id"
curl -s -H "X-Session-ID: $SESSION_ID" \
  "https://api.dhlaptop.duckdns.org/api/v1/manifest/kafka/4.1.1"
```

### Get Layers by Digest

```bash
SESSION_ID="your-session-id"
# Note: digest must include sha256: prefix
curl -s -H "X-Session-ID: $SESSION_ID" \
  "https://api.dhlaptop.duckdns.org/api/v1/layers/kafka/sha256:cb93ccd14280f5c887baf648cf66741b13aefd7ace23375b188f86ab017f7a22"
```

---

## Filesystem Snapshot (Layer-specific)

**Important:** First call `GetArtifact` to index layers, then use filesystem endpoints.

### Get Filesystem for Specific Layer

```bash
SESSION_ID="your-session-id"

# First, index the layers (call GetArtifact)
curl -s -H "X-Session-ID: $SESSION_ID" \
  "https://api.dhlaptop.duckdns.org/api/v1/artifact/kafka/4.1.1" > /dev/null

# Then get filesystem for layer 1 (first layer)
curl -s -H "X-Session-ID: $SESSION_ID" \
  "https://api.dhlaptop.duckdns.org/api/v1/artifact/kafka/4.1.1/fs?layer=1&page=1&page_size=50"

# Get filesystem for layer 2 (shows diff from layer 1)
curl -s -H "X-Session-ID: $SESSION_ID" \
  "https://api.dhlaptop.duckdns.org/api/v1/artifact/kafka/4.1.1/fs?layer=2&page=1&page_size=50"

# Get filesystem for last layer (default when layer param is omitted)
curl -s -H "X-Session-ID: $SESSION_ID" \
  "https://api.dhlaptop.duckdns.org/api/v1/artifact/kafka/4.1.1/fs?page=1&page_size=50"
```

**Query Parameters:**
| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| layer | int | last layer | Layer index (1-based) |
| filter | string | - | Filter by filename (substring) |
| type | string | all | Type filter: file, directory, all |
| page | int | 1 | Page number |
| page_size | int | 50 | Items per page |

**Response includes:**

- `layer_index` - current layer number
- `layer_digest` - digest of the layer
- `total_files` - total file count
- `total_directories` - total directory count
- `total_size` - total size in bytes
- `nodes` - filesystem tree with:
  - `name` - file/directory name
  - `path` - full path
  - `type` - file, directory, symlink
  - `size` - file size (0 for directories)
  - `mode` - permissions (octal)
  - `change_type` - added, modified, removed (for layer > 1)
  - `children` - child nodes

### Filter Filesystem Results

```bash
SESSION_ID="your-session-id"

# Filter by filename
curl -s -H "X-Session-ID: $SESSION_ID" \
  "https://api.dhlaptop.duckdns.org/api/v1/artifact/kafka/4.1.1/fs?layer=2&filter=etc&page=1&page_size=20"

# Filter by type
curl -s -H "X-Session-ID: $SESSION_ID" \
  "https://api.dhlaptop.duckdns.org/api/v1/artifact/kafka/4.1.1/fs?layer=2&type=file&page=1&page_size=20"
```

---

## Layer Analytics

### Get Layers Usage (which tags use which layers)

```bash
SESSION_ID="your-session-id"
curl -s -H "X-Session-ID: $SESSION_ID" \
  "https://api.dhlaptop.duckdns.org/api/v1/artifact/kafka/layers-usage"
```

### Get Layer Stats (size distribution)

```bash
SESSION_ID="your-session-id"
curl -s -H "X-Session-ID: $SESSION_ID" \
  "https://api.dhlaptop.duckdns.org/api/v1/artifact/kafka/4.1.1/layer-stats"
```

---

## Example: Full Workflow

```bash
#!/bin/bash
BASE_URL="https://api.dhlaptop.duckdns.org/api/v1"

# 1. Login
RESP=$(curl -s -X POST $BASE_URL/auth/login \
  -H "Content-Type: application/json" \
  -d '{"registry": "zot.denhax.ru", "username": "admin", "password": "admin"}')
SESSION=$(echo $RESP | jq -r '.session_id')
echo "Session: $SESSION"

# 2. Get tree
curl -s -H "X-Session-ID: $SESSION" "$BASE_URL/tree?page=1&page_size=5" | jq .

# 3. Get artifact info (this also indexes layers)
curl -s -H "X-Session-ID: $SESSION" "$BASE_URL/artifact/kafka/4.1.1" | jq .

# 4. Get filesystem for layer 1
curl -s -H "X-Session-ID: $SESSION" "$BASE_URL/artifact/kafka/4.1.1/fs?layer=1&page=1&page_size=10" | jq .

# 5. Get filesystem for layer 2 (diff from layer 1)
curl -s -H "X-Session-ID: $SESSION" "$BASE_URL/artifact/kafka/4.1.1/fs?layer=2&page=1&page_size=10" | jq .

# 6. Get layer stats
curl -s -H "X-Session-ID: $SESSION" "$BASE_URL/artifact/kafka/4.1.1/layer-stats" | jq .

# 7. Logout
curl -s -X POST -H "X-Session-ID: $SESSION" "$BASE_URL/auth/logout"
```

---

## Notes

- All endpoints except `/auth/login`, `/auth/status`, and `/auth/logout` require `X-Session-ID` header
- Layer index is 1-based (first layer = 1)
- When `layer` parameter is omitted, defaults to the last layer
- For filesystem diff to work correctly, call `GetArtifact` first to ensure all layer blobs are cached
- The `change_type` field shows how each file was modified relative to the previous layer:
  - `added` - new file in this layer
  - `modified` - file changed from previous layer
  - `removed` - file existed in previous layer but not in current

