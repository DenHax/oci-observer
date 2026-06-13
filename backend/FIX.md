# Backend Performance: Fix Plan

> Last updated: 2026-06-14
> Problem: First load of artifact page is very slow, "The operation was aborted"
>   errors on frontend, analytics dashboard fails on large artifacts.

---

## 0. CRITICAL — New Issues Discovered 2026-06-14

### 0.1. `EnsureAndIndexImage` blocks `GetArtifact` synchronously

**File**: `internal/transport/handler.go:195`

```go
h.artifactService.EnsureAndIndexImage(ctx, client, repo, tag, platform)  // ← BLOCKING
result, err := h.artifactService.GetArtifact(ctx, client, repo, tag, platform)
```

**Problem**: `GetArtifact` handler calls `EnsureAndIndexImage` **before** returning artifact info.
`EnsureAndIndexImage` downloads ALL layer blobs from the registry, extracts their tar contents,
and indexes them into SQLite. For a large image with many layers, this can take **minutes**.
The frontend has a 30s timeout → "The operation was aborted".

**Fix**: 
- Move `EnsureAndIndexImage` to a **background goroutine** — fire it after returning the response
- `GetArtifact` should return data from the manifest/cached layers immediately, without waiting for full indexing
- If indexing is still in progress, the response should still be fast (config/metadata is already available from the manifest without extracting tar)

### 0.2. `GetLayersUsage` has zero caching, iterates ALL tags sequentially

**File**: `internal/service/artifact_service.go:204-263`

```go
func (s *ArtifactService) GetLayersUsage(ctx context.Context, client registry.RegistryClient, repo string) (*tree.LayersUsageResult, error) {
    tags, err := client.GetTags(ctx, repo)  // ← gets ALL tags
    ...
    for _, tag := range tags {
        imageInfo, _, err := client.GetLayersByManifestDigest(ctx, repo, tag, "", true)  // ← N network calls
        ...
    }
}
```

**Problem**: For a repo with 50+ tags, this makes 50+ sequential network calls to the registry.
Each call fetches the full manifest + config. No caching at any level (no SQLite, no Redis, no in-memory).
For repos with large manifests (many layers), the endpoint can easily take 60+ seconds.

**Fix**:
- Cache the result in SQLite (keyed by `repo` → JSON blob of `LayersUsageResult`)
- Invalidate cache when tags change (or use TTL-based invalidation: e.g., 5 minutes)
- Consider batching or parallelizing tag iteration with `errgroup`

### 0.3. `GetLayerStats` computes `file_stats`, `fs_stats`, `top_files` synchronously for every layer

**File**: `internal/service/artifact_service.go:301-438`

**Problem**: Inside `GetLayerStats`, for EVERY layer (including empty/config-only layers):
- `computeLayerFileStats(i)` → extracts tar `i` (2 tar reads per call)
- `fsview.GetOrBuildCumulative(0..i)` and `GetOrBuildCumulative(0..i-1)` → extracts cumulative (2i tar reads)
- `ComputeDiff` between cumulative snapshots
- `computeUnarchivedFsSize(i)` as fallback → extracts 0..i (i tar reads)

For 30 layers → ~900 tar decompressions total. Each decompression reads a gzipped tar blob from disk.

**Fix**:
- Compute `file_stats`, `fs_stats`, `top_files` at index time (in `EnsureAndIndexImage`) and store in SQLite
- `GetLayerStats` reads precomputed values from SQLite instead of recomputing
- Already partially addressed by existing Phase 3 plan (SQLite `layer_stats` table), but needs implementation priority

### 0.4. `GetLayerStats` makes unnecessary per-layer calls for empty/config-only layers

**File**: `internal/service/artifact_service.go:354-408`

**Problem**: The loop iterates ALL layers including empty ones (ENV, LABEL, CMD, etc. — lines 265-289).
For empty layers, the code still enters the `if isEmpty` branch but skips heavy computation.
However, the true problem is that for non-empty layers, ALL the heavy computation happens inline.

**Fix**: 
- Skip empty layers in the heavy computation path (already done, but verify)
- Precompute at index time (same as 0.3)

### 0.5. Integration tests were silently removed

**File**: `backend/integration/fs_test.go`

**Problem**: The latest commit `17f0635` removed `TestLayerStatsFsStats` and `TestLayerStatsTopFiles`
integration tests (they were truncated — note the `\ No newline at end of file` markers in the diff).
These tests validated `fs_stats` and `top_files` behavior for `traefik:v3.6.7`.

**Fix**: Restore the removed tests.

---

## 1. Root Cause Summary

Every HTTP request that touches layers **re-extracts every gzipped tar from disk**
and **recomputes every diff from scratch**. There is zero reuse between requests:

| Endpoint | What it does per request | Tar reads |
|----------|--------------------------|-----------|
| `GET /artifact/{repo}/{tag}/fs?layer=N` | Extracts layers 0..N twice (current + previous for diff) | ~2N |
| `GET /artifact/{repo}/{tag}/layer-stats` | For each of M layers: `computeLayerFileStats(i)` extracts i and i-1; `computeUnarchivedFsSize(i)` extracts 0..i; plus own cumulative diff 0..i-1 and 0..i | ~M² |
| `GET /artifact/{repo}/{tag}/file` | Searches layers from N down to 0, extracting each | up to N |

For an image with 30 layers × 50K files each: **~900 tar decompressions** per `layer-stats` call.

---

## 2. Architectural Bottlenecks

### 2.1. SQLite `file_index` table is defined but NEVER populated

File: `backend/internal/cache/sqlite.go`

The `file_index` table has a full schema (`layer_digest`, `path`, `file_type`,
`size`, `mode`) and query methods (`GetFilesByLayer`, `GetFileByPath`), but
**no code path ever calls `InsertFileEntry`**. Every read goes directly to
gzipped tar blobs on disk via `fsview.ExtractFilesFromFile()`.

All the infrastructure for caching is there — it's just not wired in.

### 2.2. O(N²) cumulative extraction in `GetFilesystem`

File: `backend/internal/fsview/fsview.go`, lines 49–99

```go
// mode=full:
for i := 0; i < layerIndex; i++ {               // N tar reads
    files = append(files, ExtractFilesFromFile(layers[i])...)
}
// AND THEN:
for i := 0; i < layerIndex - 1; i++ {           // N-1 tar reads
    previousFiles = append(previousFiles, ExtractFilesFromFile(layers[i])...)
}
```

Every request for a deeper layer re-reads ALL earlier layers.

### 2.3. O(N²) cumulative extraction in `GetLayerStats`

File: `backend/internal/service/artifact_service.go`, lines 289–421

For each layer `i`, the method calls:
- `computeLayerFileStats(i)` → extracts tar `i` and `i-1` (2 reads)
- Its own cumulative diff → extracts 0..`i-1` and 0..`i` (2i reads)
- `computeUnarchivedFsSize(i)` → extracts 0..`i` (i reads)

Total: sum(2 + 2i + i) for i=1..M = M² + 2M ≈ **M² tar reads**.

### 2.4. No cross-request caching

`GetFilesystem`, `GetLayerStats`, `computeLayerFileStats`, and
`computeUnarchivedFsSize` all independently call `ExtractFilesFromFile()`
for the same layers. No memoization, no shared state.

### 2.5. `fsview.go` `full` and `diff` modes are identical

Lines 49–73 and 74–99 in `fsview.go` are **identical code** — the `if mode == "full"`
and `else` branches do exactly the same thing. The `mode` flag only affects
which `FilterNodesByChangeType` is applied at the end. This doubles the
perceived code to maintain and suggests the original intent (diff mode = only
changed files) was never properly implemented.

---

## 3. Observable Symptoms

| Symptom | Root Cause | Affected Endpoint |
|---------|------------|-------------------|
| Radar chart doesn't render | `layer-stats` times out (M² tar reads) | `GET /layer-stats` |
| Layers×Tags table doesn't render | same — `layer-stats` is data source for both | `GET /layer-stats` |
| No added/modified/removed file info | FS computation never finishes | `GET /fs` in diff mode |
| No reaction when switching FS layer | each layer switch re-extracts ALL layers from scratch | `GET /fs?layer=N` |
| UI freezes completely | backend saturates all CPU cores | all of the above in flight |

---

## 4. Fix Plan (Phased)

### Phase 1 — Populate SQLite `file_index` from cached blobs

**Files to touch:**
- `internal/cache/cache.go` — new method `CacheBlobAndIndex(ctx, layerDigest, blobPath) error`
  - Called from `EnsureBlob` after download: re-open the cached blob, extract via `ExtractFilesFromFile`, call `InsertFileEntry` for each file
- `internal/fsview/fsview.go` — add a `*cache.Cache` dependency (or receive `GetFilesByLayer` function)
  - `GetFilesystem()`: replace `ExtractFilesFromFile(blobPath)` → `cache.GetFilesByLayer(layerDigest)`
  - `GetFileContent()` / `DownloadFile()`: same replacement
- `internal/fsview/fsview.go` — handle missing rows (first access before cache populated): fall back to `ExtractFilesFromFile`, then write to DB for next time

**Effect:** After first extraction, every subsequent call reads from SQLite
(milliseconds instead of seconds per layer). Eliminates 90% of repeated
gzip/tar work.

### Phase 2 — Incremental cumulative FS cache (in-memory)

**Files to touch:**
- New file `internal/service/layer_cache.go` (or add to `service/artifact_service.go`)
- `sync.Map` keyed by `(repo, tag, layerIndex)` → `[]fsview.FileInfo` (merged cumulative snapshot)
- `GetFilesystem`: if cache has layer `N-1`, just extract ONLY layer N and merge. Save result for N.
- `GetLayerStats`: same incremental approach for computing fs_stats.

**Effect:** Reduces per-request tar reads from O(N²) to O(1). ~10–20 lines of code.

### Phase 3 — Precompute and persist layer stats at index time

**Files to touch:**
- `internal/cache/sqlite.go` — new table `layer_stats`:
  ```sql
  CREATE TABLE IF NOT EXISTS layer_stats (
      image TEXT NOT NULL,
      layer_order INTEGER NOT NULL,
      file_stats JSON,
      fs_stats JSON,
      unarchived_fs_size INTEGER,
      top_files JSON,
      PRIMARY KEY (image, layer_order)
  );
  ```
- `internal/service/artifact_service.go` — in `EnsureAndIndexImage()`: after all blob caches complete, run the layer stats computation once and write to SQLite
- `internal/service/artifact_service.go` — `GetLayerStats()`: read from SQLite instead of recomputing

**Effect:** `GET /layer-stats` becomes a single SELECT query. Endpoint becomes
instant regardless of image size.

### Phase 4 — Memoize `GetFilesystem` results (in-memory TTL cache)

**Files to touch:**
- `internal/service/artifact_service.go` — add LRU/simple map cache:
  `map[(repo, tag, layerIndex)]*tree.FSResult` with TTL (e.g. 5 min)
- On subsequent requests for same layer: return cached result immediately
- On request for different layer: compute diff only from nearest cached snapshot

**Effect:** Layer switching in the UI becomes instant after first load.

### Phase 5 — Minor optimizations

**Files to touch:**
- `internal/fsview/tar.go` — `BuildFileTree`: pre-allocate `nodeMap` with
  `make(map[string]*TreeNode, len(sortedFiles))` to avoid rehashing
- `internal/fsview/tar.go` — `splitPath`: can use `strings.Split` instead of
  byte-by-byte; or at least use `strings.Builder`
- `internal/fsview/fsview.go` — deduplicate the identical `if/else` branches
  for `full`/`diff` modes

### Phase 6 — Monitoring and diagnostics

- Add `go tool pprof` endpoints (or `net/http/pprof`) to trace CPU/memory per endpoint
- Add `X-Request-Duration` header for debugging slow requests

---

## 5. Priority Order

```
CRITICAL: Fix 0.1 (EnsureAndIndexImage blocking)  → UNBLOCK first page load
CRITICAL: Fix 0.2 (GetLayersUsage caching)         → UNBLOCK analytics dashboard
Phase 1 (SQLite file_index)                        → HIGHEST IMPACT, do third
Phase 2 (incremental FS cache)                     → CHEAP, do fourth (or in parallel with 1)
Phase 3 (precomputed stats / Fix 0.3 + 0.4)        → HIGH IMPACT, do fifth
Phase 4 (memoization)                              → NICE TO HAVE
Phase 5 (micro-optimizations)                      → LOW PRIORITY
Phase 6 (monitoring)                               → LOW PRIORITY
Fix 0.5 (restore integration tests)                → DO ALONGSIDE Phase 3
```

---

## 6. Key Files Reference

| File | Role |
|------|------|
| `internal/fsview/tar.go` | `ExtractFilesFromFile` — the expensive function (gzip decompress + tar iterate) |
| `internal/fsview/fsview.go` | `GetFilesystem` — O(N²) loops, identical full/diff branches |
| `internal/fsview/diff.go` | `ComputeDiff` — cheap (map lookups), doesn't need optimization |
| `internal/service/artifact_service.go` | `GetLayerStats` — heaviest endpoint, calls everything |
| `internal/cache/cache.go` | `EnsureBlob` — where new blobs arrive; hook point for Phase 1 |
| `internal/cache/sqlite.go` | `file_index` table — all schema ready, just needs INSERT calls |

---

## 7. Test Commands

```bash
go test ./internal/fsview/... -v -short   # unit tests for fsview
go test ./internal/cache/... -v -short    # unit tests for cache
go test ./internal/service/... -v -short  # unit tests for service
go test ./... -v -short                   # all unit tests
go vet ./...                              # static analysis
```
