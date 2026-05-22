package cache

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEscapeRepo(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"library/nginx", "library__nginx"},
		{"library/alpine", "library__alpine"},
		{"nixos", "nixos"},
		{"my-repo/test", "my-repo__test"},
		{"a/b/c/d", "a__b__c__d"},
	}

	for _, tt := range tests {
		result := EscapeRepo(tt.input)
		if result != tt.expected {
			t.Errorf("EscapeRepo(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestUnescapeRepo(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"library__nginx", "library/nginx"},
		{"library__alpine", "library/alpine"},
		{"nixos", "nixos"},
		{"my-repo__test", "my-repo/test"},
		{"a__b__c__d", "a/b/c/d"},
	}

	for _, tt := range tests {
		result := UnescapeRepo(tt.input)
		if result != tt.expected {
			t.Errorf("UnescapeRepo(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestEscapeUnescapeRoundTrip(t *testing.T) {
	repos := []string{
		"library/nginx",
		"nixos",
		"my-repo/test/app",
		"a",
	}

	for _, repo := range repos {
		escaped := EscapeRepo(repo)
		unescaped := UnescapeRepo(escaped)
		if unescaped != repo {
			t.Errorf("Round trip failed for %q: got %q", repo, unescaped)
		}
	}
}

func TestBlobPath(t *testing.T) {
	blobDir := "/tmp/blobs"
	digest := "sha256:2ca093bde14115b85c65c56202a1d0df29b9d2c24b7acb6a13be0d9bfb94384f"

	expected := filepath.Join(blobDir, "2c", "a093bde14115b85c65c56202a1d0df29b9d2c24b7acb6a13be0d9bfb94384f")
	result := BlobPath(blobDir, digest)

	if result != expected {
		t.Errorf("BlobPath() = %q, want %q", result, expected)
	}
}

func TestNewConfig(t *testing.T) {
	cfg, err := NewConfig()
	if err != nil {
		t.Fatalf("NewConfig() error = %v", err)
	}

	if cfg.BaseDir == "" {
		t.Error("BaseDir should not be empty")
	}

	if cfg.TTL != 30*24*hour {
		t.Errorf("TTL = %v, want 30 days", cfg.TTL)
	}

	expectedBlobDir := filepath.Join(cfg.BaseDir, "blobs", "sha256")
	if cfg.BlobDir != expectedBlobDir {
		t.Errorf("BlobDir = %v, want %v", cfg.BlobDir, expectedBlobDir)
	}

	expectedManDir := filepath.Join(cfg.BaseDir, "manifests")
	if cfg.ManDir != expectedManDir {
		t.Errorf("ManDir = %v, want %v", cfg.ManDir, expectedManDir)
	}

	expectedDBPath := filepath.Join(cfg.BaseDir, "index.db")
	if cfg.DBPath != expectedDBPath {
		t.Errorf("DBPath = %v, want %v", cfg.DBPath, expectedDBPath)
	}
}

func TestEnsureDirs(t *testing.T) {
	tmpDir := t.TempDir()
	cfg := &Config{
		BaseDir: filepath.Join(tmpDir, "oci-cache"),
		BlobDir: filepath.Join(tmpDir, "oci-cache", "blobs", "sha256"),
		ManDir:  filepath.Join(tmpDir, "oci-cache", "manifests"),
	}

	if err := cfg.EnsureDirs(); err != nil {
		t.Fatalf("EnsureDirs() error = %v", err)
	}

	checkDir := func(path string) {
		info, err := os.Stat(path)
		if err != nil {
			t.Errorf("Failed to stat %q: %v", path, err)
		}
		if !info.IsDir() {
			t.Errorf("%q is not a directory", path)
		}
	}

	checkDir(cfg.BaseDir)
	checkDir(cfg.BlobDir)
	checkDir(cfg.ManDir)
}

const hour = 3600000000000
