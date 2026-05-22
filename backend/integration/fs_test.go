package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
)

const (
	baseURL     = "https://api.dhlaptop.duckdns.org"
	registryURL = "zot.denhax.ru"
	username    = "admin"
	password    = "admin"
)

type SessionResponse struct {
	SessionID string `json:"session_id"`
}

type FSResult struct {
	LayerIndex       int      `json:"layer_index"`
	LayerDigest      string   `json:"layer_digest"`
	TotalFiles       int      `json:"total_files"`
	TotalDirectories int      `json:"total_directories"`
	TotalSize        int64    `json:"total_size"`
	Nodes            []FSNode `json:"nodes"`
}

type FSNode struct {
	Name       string   `json:"name"`
	Path       string   `json:"path"`
	Type       string   `json:"type"`
	Size       int64    `json:"size"`
	Mode       int      `json:"mode"`
	ModeString string   `json:"mode_string"`
	Uid        int      `json:"uid"`
	Gid        int      `json:"gid"`
	ChangeType string   `json:"change_type"`
	Children   []FSNode `json:"children"`
}

type LayerStatsResult struct {
	Layers         []LayerStatItem `json:"layers"`
	TotalSize      int64           `json:"total_size"`
	TotalSizeHuman string          `json:"total_size_human"`
}

type LayerStatItem struct {
	Index            int           `json:"index"`
	Size             int64         `json:"size"`
	Digest           string        `json:"digest"`
	Percent          float64       `json:"percent"`
	Command          string        `json:"command"`
	FileStats        *FileStats    `json:"file_stats"`
	FsStats          *FileStats    `json:"fs_stats"`
	TopFiles         []TopFileEntry `json:"top_files"`
	UnarchivedFsSize int64         `json:"unarchived_fs_size"`
}

type TopFileEntry struct {
	Rank      int    `json:"rank"`
	Path      string `json:"path"`
	Size      int64  `json:"size"`
	SizeHuman string `json:"size_human"`
}

type FileStats struct {
	TotalFiles       int   `json:"total_files"`
	AddedFiles       int   `json:"added_files"`
	ModifiedFiles    int   `json:"modified_files"`
	RemovedFiles     int   `json:"removed_files"`
	WrittenBytes     int64 `json:"written_bytes"`
	OverwrittenBytes int64 `json:"overwritten_bytes"`
	DeletedBytes     int64 `json:"deleted_bytes"`
}

func getSession(t *testing.T) string {
	reqBody := fmt.Sprintf(`{"registry":"%s","username":"%s","password":"%s"}`, registryURL, username, password)
	resp, err := http.Post(baseURL+"/api/v1/auth/login", "application/json", strings.NewReader(reqBody))
	if err != nil {
		t.Fatalf("Failed to login: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Login failed with status %d", resp.StatusCode)
	}

	var session SessionResponse
	if err := json.NewDecoder(resp.Body).Decode(&session); err != nil {
		t.Fatalf("Failed to decode session: %v", err)
	}

	return session.SessionID
}

func findNodeByPath(nodes []FSNode, path string) *FSNode {
	for _, node := range nodes {
		if node.Path == path {
			return &node
		}
		if len(node.Children) > 0 {
			if found := findNodeByPath(node.Children, path); found != nil {
				return found
			}
		}
	}
	return nil
}

func countChangedFiles(nodes []FSNode) (added, modified, removed int) {
	for _, node := range nodes {
		switch node.ChangeType {
		case "added":
			added++
		case "modified":
			modified++
		case "removed":
			removed++
		}
		if len(node.Children) > 0 {
			a, m, r := countChangedFiles(node.Children)
			added += a
			modified += m
			removed += r
		}
	}
	return
}

func TestFullModeChangeType(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "1" {
		t.Skip("Skipping integration test")
	}

	session := getSession(t)
	client := &http.Client{}

	// Test traefik:v3.6.7 layer=4 full mode
	// Layer 4 is "RUN wget traefik" - should have traefik binary as "added"
	req, _ := http.NewRequest("GET", baseURL+"/api/v1/artifact/traefik/v3.6.7/fs?layer=4&mode=full", nil)
	req.Header.Set("X-Session-ID", session)

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Request failed with status %d", resp.StatusCode)
	}

	var result FSResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Failed to decode: %v", err)
	}

	// Find /usr/local/bin/traefik
	traefik := findNodeByPath(result.Nodes, "/usr/local/bin/traefik")
	if traefik == nil {
		t.Fatal("traefik binary not found in filesystem")
	}

	if traefik.ChangeType != "added" {
		t.Errorf("Expected change_type='added' for traefik binary, got '%s'", traefik.ChangeType)
	}

	// Verify it's a file with size
	if traefik.Type != "file" {
		t.Errorf("Expected type='file', got '%s'", traefik.Type)
	}
	if traefik.Size == 0 {
		t.Error("Expected non-zero size for traefik binary")
	}

	t.Logf("Full mode test passed: traefik binary has change_type='%s', size=%d", traefik.ChangeType, traefik.Size)
}

func TestDiffModeShowsOnlyChanged(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "1" {
		t.Skip("Skipping integration test")
	}

	session := getSession(t)
	client := &http.Client{}

	// Test traefik:v3.6.7 layer=4 diff mode
	req, _ := http.NewRequest("GET", baseURL+"/api/v1/artifact/traefik/v3.6.7/fs?layer=4&mode=diff", nil)
	req.Header.Set("X-Session-ID", session)

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Request failed with status %d", resp.StatusCode)
	}

	var result FSResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Failed to decode: %v", err)
	}

	// In diff mode, should only show changed files with parent directories
	// Count changed files
	added, modified, removed := countChangedFiles(result.Nodes)

	if added == 0 && modified == 0 && removed == 0 {
		t.Error("Diff mode should show at least some changed files")
	}

	// Find traefik binary
	traefik := findNodeByPath(result.Nodes, "/usr/local/bin/traefik")
	if traefik == nil {
		t.Fatal("traefik binary not found in diff mode")
	}

	if traefik.ChangeType != "added" {
		t.Errorf("Expected change_type='added' for traefik binary in diff mode, got '%s'", traefik.ChangeType)
	}

	t.Logf("Diff mode test passed: added=%d, modified=%d, removed=%d", added, modified, removed)
}

func TestLayerStatsDigest(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "1" {
		t.Skip("Skipping integration test")
	}

	session := getSession(t)
	client := &http.Client{}

	// Test traefik:v3.6.7 layer-stats
	req, _ := http.NewRequest("GET", baseURL+"/api/v1/artifact/traefik/v3.6.7/layer-stats", nil)
	req.Header.Set("X-Session-ID", session)

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Request failed with status %d", resp.StatusCode)
	}

	var result LayerStatsResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Failed to decode: %v", err)
	}

	// traefik:v3.6.7 should have 9 layers (4 real + 5 empty)
	if len(result.Layers) != 9 {
		t.Errorf("Expected 9 layers, got %d", len(result.Layers))
	}

	// Check real layers have proper digest (not "empty")
	realLayers := 0
	emptyLayers := 0
	for _, layer := range result.Layers {
		if layer.Digest == "empty" {
			emptyLayers++
		} else if strings.HasPrefix(layer.Digest, "sha256:") {
			realLayers++
		}

		// Check file_stats for real layers
		if layer.Digest != "empty" && layer.FileStats == nil {
			t.Errorf("Layer %d has digest but no file_stats", layer.Index)
		}
	}

	if realLayers != 4 {
		t.Errorf("Expected 4 real layers, got %d", realLayers)
	}
	if emptyLayers != 5 {
		t.Errorf("Expected 5 empty layers, got %d", emptyLayers)
	}

	// Check layer 4 (RUN wget traefik) has correct file_stats
	layer4 := result.Layers[3] // index is 1-based, so index 3 = layer 4
	if layer4.FileStats == nil {
		t.Fatal("Layer 4 should have file_stats")
	}
	if layer4.FileStats.AddedFiles < 1 {
		t.Errorf("Layer 4 should have at least 1 added file (traefik binary), got %d", layer4.FileStats.AddedFiles)
	}

	t.Logf("Layer-stats test passed: real=%d, empty=%d", realLayers, emptyLayers)
}

func TestDiffModeFilterByChangeType(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "1" {
		t.Skip("Skipping integration test")
	}

	session := getSession(t)
	client := &http.Client{}

	// Test filter by change_type=added
	req, _ := http.NewRequest("GET", baseURL+"/api/v1/artifact/traefik/v3.6.7/fs?layer=4&mode=diff&change_type=added", nil)
	req.Header.Set("X-Session-ID", session)

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Request failed with status %d", resp.StatusCode)
	}

	var result FSResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Failed to decode: %v", err)
	}

	// All files should have change_type=added or be parent directories
	added, modified, removed := countChangedFiles(result.Nodes)
	if modified > 0 || removed > 0 {
		t.Errorf("Filter by 'added' should not show modified or removed, got modified=%d, removed=%d", modified, removed)
	}

	t.Logf("Filter test passed: added=%d, modified=%d, removed=%d", added, modified, removed)
}

func TestLayerStatsFsStats(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "1" {
		t.Skip("Skipping integration test")
	}

	session := getSession(t)
	client := &http.Client{}

	req, _ := http.NewRequest("GET", baseURL+"/api/v1/artifact/traefik/v3.6.7/layer-stats", nil)
	req.Header.Set("X-Session-ID", session)

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Request failed with status %d", resp.StatusCode)
	}

	var result LayerStatsResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Failed to decode: %v", err)
	}

	// Layer 5 is COPY entrypoint.sh (1-based index 5 = 0-based index 4)
	// fs_stats should show correct cumulative behavior:
	//   added_files=1 (entrypoint.sh), removed_files=0
	if len(result.Layers) < 5 {
		t.Fatal("Expected at least 5 layers")
	}

	layer5 := result.Layers[4]
	if layer5.FsStats == nil {
		t.Fatal("Layer 5 should have fs_stats")
	}
	if layer5.FsStats.AddedFiles != 1 {
		t.Errorf("Layer 5 fs_stats.added_files expected 1 (entrypoint.sh), got %d", layer5.FsStats.AddedFiles)
	}
	if layer5.FsStats.RemovedFiles != 0 {
		t.Errorf("Layer 5 fs_stats.removed_files expected 0, got %d", layer5.FsStats.RemovedFiles)
	}
	if layer5.FsStats.ModifiedFiles != 0 {
		t.Errorf("Layer 5 fs_stats.modified_files expected 0, got %d", layer5.FsStats.ModifiedFiles)
	}
	if layer5.FsStats.WrittenBytes != 419 && layer5.FsStats.WrittenBytes != 374 {
		t.Errorf("Layer 5 fs_stats.written_bytes expected 419 (entrypoint.sh), got %d", layer5.FsStats.WrittenBytes)
	}

	// Layer 4 is RUN traefik - should show traefik binary added
	// (usr/local/bin/ already exists from alpine layer, so only traefik binary is new)
	layer4 := result.Layers[3]
	if layer4.FsStats == nil {
		t.Fatal("Layer 4 should have fs_stats")
	}
	if layer4.FsStats.AddedFiles != 1 {
		t.Errorf("Layer 4 fs_stats.added_files expected 1 (traefik binary), got %d", layer4.FsStats.AddedFiles)
	}
	if layer4.FsStats.RemovedFiles != 0 {
		t.Errorf("Layer 4 fs_stats.removed_files expected 0, got %d", layer4.FsStats.RemovedFiles)
	}

	t.Logf("fs_stats test passed: layer5 added=%d removed=%d, layer4 added=%d removed=%d",
		layer5.FsStats.AddedFiles, layer5.FsStats.RemovedFiles,
		layer4.FsStats.AddedFiles, layer4.FsStats.RemovedFiles)
}

func TestLayerStatsTopFiles(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "1" {
		t.Skip("Skipping integration test")
	}

	session := getSession(t)
	client := &http.Client{}

	req, _ := http.NewRequest("GET", baseURL+"/api/v1/artifact/traefik/v3.6.7/layer-stats", nil)
	req.Header.Set("X-Session-ID", session)

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Request failed with status %d", resp.StatusCode)
	}

	var result LayerStatsResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Failed to decode: %v", err)
	}

	// Check top_files in layer 5 (last real layer = full cumulative state)
	// Should contain /usr/local/bin/traefik as the largest file
	layer5 := result.Layers[4]
	if len(layer5.TopFiles) == 0 {
		t.Fatal("Layer 5 should have top_files")
	}

	// First entry should be the traefik binary
	top1 := layer5.TopFiles[0]
	if top1.Rank != 1 {
		t.Errorf("Expected rank=1, got %d", top1.Rank)
	}
	if top1.Path != "/usr/local/bin/traefik" {
		t.Errorf("Expected top file /usr/local/bin/traefik, got '%s'", top1.Path)
	}
	if top1.Size <= 0 {
		t.Errorf("Expected positive size for traefik binary, got %d", top1.Size)
	}
	if top1.SizeHuman == "" {
		t.Error("Expected non-empty size_human")
	}

	// Verify there are at most 10 entries
	if len(layer5.TopFiles) > 10 {
		t.Errorf("Expected at most 10 top files, got %d", len(layer5.TopFiles))
	}

	// Verify top files are sorted by size descending
	for i := 1; i < len(layer5.TopFiles); i++ {
		if layer5.TopFiles[i].Size > layer5.TopFiles[i-1].Size {
			t.Errorf("Top files not sorted descending at index %d: %d < %d",
				i, layer5.TopFiles[i-1].Size, layer5.TopFiles[i].Size)
		}
	}

	t.Logf("Top files test passed: top1=%s size=%d, total_top_files=%d",
		top1.Path, top1.Size, len(layer5.TopFiles))
}
