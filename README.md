# OCI Registry Viewer

A web interface for browsing and analyzing OCI image registries. The registry is represented as an interactive tree — directories form branches, repositories and their artifacts form leaves — making it easy to navigate, inspect, and audit container images.

---

## Features

### Registry Tree Navigation

Interactive tree view of the entire registry with the following capabilities:

- **Lazy loading** — directory contents are fetched on demand as you expand nodes
- **Search** — filter nodes by name substring (300 ms debounce)
- **Sorting** — sort by name (default), repository count, tag count, or size, in ascending or descending order
- **Visual hierarchy** — distinct icons for directories, repositories, and artifacts; open/closed folder states
- **Tags preview** — up to 3 latest tags shown inline with a "+N more" popup for the rest
- **Pagination** — configurable page size for tree responses

### Artifact Details

Comprehensive view of a selected artifact (image):

- **Metadata** — architecture, OS, total size, layer count, Layer Reuse Coefficient (LRC) with color-coded progress bar
- **Tags table** — all tags in the repository with sizes; current tag is highlighted
- **Configuration** — structured display of CMD, ENV, Entrypoint, Volumes, ExposedPorts, User, Workdir, Labels, and other image config fields (accordion collapsible)
- **Annotations** — JSON annotations from the manifest
- **Subject** — referenced subject manifest if present

### Filesystem Browser

_Tab: Filesystem_

Explore the artifact's filesystem as a recursive tree:

- **Full mode** — complete snapshot of the merged filesystem across all layers
- **Diff mode** — view only files that were added, modified, or removed in a specific layer
- **Layer selector** — choose which layer's perspective to view (or the full merge)
- **Filters** — by name substring, type (file / directory), and change type (added / modified / removed)
- **Recursive tree table** — columns: icon, name, permissions (mode), UID:GID, size, change type badge
- **Symlink support** — displays symlink targets inline
- **Summary bar** — total files, directories, and size at the bottom

### Layer Analysis

_Tab: Layers_

Detailed breakdown of each layer in the artifact:

- **Layer list** — index, build command, compressed size, proportional size bar
- **Change badges** — +N added, ~N modified, -N removed per layer
- **Layer detail panel** (on selection):
  - Size, command, digest
  - Percentage of total artifact size
  - Uncompressed size
  - **file_stats** — added / modified / removed file counts and bytes at the tar level
  - **fs_stats** — same statistics computed from the cumulative merged filesystem
  - **Top 10 files** — largest files in the layer with sortable size column
- **Summary bar** — total layer count, total file count, total compressed size

### Layers × Tags Matrix & Layer Reuse Coefficient (LRC)

_Tab: Analytics_

Analyze layer sharing across tags in a repository:

- **Layers × Tags matrix** — rows represent layers, columns represent tags; cells indicate whether a tag uses a layer (●) or not (−)
- **Sortable columns** — by index, size, coverage percentage, or individual tag columns
- **Coverage badges** — per-layer coverage with progress bars
- **Pie chart** — visual distribution of layer sizes (Recharts), with sortable collapsible legend
- **Layer Reuse Coefficient (LRC)** — a 0–1 metric indicating how well layers are shared across tags:
  - Green (≥ 0.5) — high reuse
  - Yellow (≥ 0.2) — moderate reuse
  - Red (< 0.2) — low reuse
- **Storage savings** — estimated bytes saved thanks to shared layers

### File Content Preview & Download

- **View** — fetch and display file content as text (for text files)
- **Download** — download any file as a binary stream

### Authentication

- **Login** — authenticate with registry URL, username, and password
- **Session** — session ID is returned by the server and persisted in `localStorage` (survives page refresh)
- **Logout** — clears session both client-side and server-side
- **Error handling** — localized error messages for invalid credentials, unreachable registry, etc.

### Internationalization

- Two fully translated locales: **English** and **Russian**
- Language switcher in the navigation bar
- All UI text, error messages, and tooltips are i18n-aware

---

## Limitations

- **Artifact type** — only **OCI Image manifests** (Docker V2 Manifest Schema 2, OCI Image) are supported. OCI Index, Helm Charts, and other OCI artifact types cannot be browsed or inspected.
- **Sessions** — stored in server memory; all sessions are lost on restart. (Valkey / Redis integration is planned in the architecture.)
- **File endpoints** — `/artifact/{repo}/{tag}/file` and `/download` return gzip-compressed content instead of decompressed file content (known issue).
- **Multi‑arch** — the architecture / platform switcher for multi‑arch images is not yet implemented.
- **Tree pagination** — the backend supports paginated tree responses, but the frontend does not currently provide page navigation controls.
- **Frontend tests** — unit tests for the frontend are not yet written.

---

## Quick Start

```bash
# Clone the repository
git clone https://github.com/your-org/oci-registry-viewer.git
cd oci-registry-viewer

# Run with podman-compose (or docker compose)
podman-compose -f compose.yml up --build
```

The web interface is served on **port 8080** by default. Configure the target registry, credentials, and other settings via environment variables (see `compose.yml`).

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `REGISTRY_URL` | Target OCI registry URL | `https://zot.dhlaptop.duckdns.org` |
| `REGISTRY_USER` | Registry username | `admin` |
| `REGISTRY_PASSWORD` | Registry password | `admin` |
| `CACHE_PATH` | Path to SQLite cache database | `/data/cache.db` |
| `STATIC_PATH` | Path to frontend static files | `./frontend/dist` |
| `PORT` | Server port | `8080` |

---

## Tech Stack

| Layer | Technology |
|-------|-----------|
| **Backend** | Go 1.25, gorilla/mux, google/go-containerregistry |
| **Frontend** | React 19, TypeScript, Vite, Recharts |
| **Cache** | SQLite (layer blob cache) |
| **Deployment** | Docker / Podman, podman-compose |

---

## License

MIT
