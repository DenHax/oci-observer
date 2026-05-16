package cache

import (
	"os"
	"path/filepath"
	"time"
)

type Config struct {
	BaseDir  string
	TTL      time.Duration
	BlobDir  string
	ManDir   string
	DBPath   string
}

func NewConfig() (*Config, error) {
	baseDir, err := os.UserCacheDir()
	if err != nil || baseDir == "" {
		baseDir = "/tmp"
	}

	ociCacheDir := filepath.Join(baseDir, "oci-cache")

	return &Config{
		BaseDir:  ociCacheDir,
		TTL:      30 * 24 * time.Hour,
		BlobDir:  filepath.Join(ociCacheDir, "blobs", "sha256"),
		ManDir:   filepath.Join(ociCacheDir, "manifests"),
		DBPath:   filepath.Join(ociCacheDir, "index.db"),
	}, nil
}

func (c *Config) EnsureDirs() error {
	dirs := []string{c.BaseDir, c.BlobDir, c.ManDir}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	return nil
}

func EscapeRepo(repo string) string {
	return escapeString(repo, "__")
}

func UnescapeRepo(escaped string) string {
	return unescapeString(escaped, "__")
}

func escapeString(s, sep string) string {
	result := ""
	for _, c := range s {
		if c == '/' {
			result += sep
		} else {
			result += string(c)
		}
	}
	return result
}

func unescapeString(s, sep string) string {
	result := ""
	i := 0
	for i < len(s) {
		if len(s) >= i+len(sep) && s[i:i+len(sep)] == sep {
			result += "/"
			i += len(sep)
		} else {
			result += string(s[i])
			i++
		}
	}
	return result
}

func BlobPath(blobDir, digest string) string {
	if len(digest) < 9 {
		return ""
	}
	return filepath.Join(blobDir, digest[7:9], digest[9:])
}