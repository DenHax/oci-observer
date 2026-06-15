package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/name"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"github.com/sirupsen/logrus"
)

type Cache struct {
	config *Config
	sqlite *SQLite
	logger *logrus.Logger
	client *http.Client
}

func NewCache(cfg *Config, logger *logrus.Logger) (*Cache, error) {
	if err := cfg.EnsureDirs(); err != nil {
		return nil, fmt.Errorf("failed to ensure dirs: %w", err)
	}

	db, err := NewSQLite(cfg.DBPath)
	if err != nil {
		return nil, fmt.Errorf("failed to init sqlite: %w", err)
	}

	return &Cache{
		config: cfg,
		sqlite: db,
		logger: logger,
		client: &http.Client{Timeout: 30 * time.Second},
	}, nil
}

func (c *Cache) Close() error {
	return c.sqlite.Close()
}

func (c *Cache) SQLite() *SQLite {
	return c.sqlite
}

func (c *Cache) Config() *Config {
	return c.config
}

func (c *Cache) EnsureBlob(ctx context.Context, registry string, creds Credentials, repo, digest string) (string, error) {
	blobPath := BlobPath(c.config.BlobDir, digest)

	if _, err := os.Stat(blobPath); err == nil {
		return blobPath, nil
	}

	if err := os.MkdirAll(filepath.Dir(blobPath), 0755); err != nil {
		return "", err
	}

	ref, err := name.NewDigest(registry + "/" + repo + "@" + digest)
	if err != nil {
		return "", err
	}

	auth := &authn.Basic{Username: creds.Username, Password: creds.Password}

	layer, err := remote.Layer(ref, remote.WithAuth(auth))
	if err != nil {
		return "", fmt.Errorf("failed to fetch layer: %w", err)
	}

	reader, err := layer.Compressed()
	if err != nil {
		return "", fmt.Errorf("failed to get reader: %w", err)
	}
	defer reader.Close()

	file, err := os.Create(blobPath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	_, err = io.Copy(file, reader)
	if err != nil {
		return "", err
	}

	return blobPath, nil
}

func (c *Cache) EnsureManifest(ctx context.Context, registry string, creds Credentials, repo, tag string) (string, error) {
	escapedRepo := EscapeRepo(repo)
	manPath := filepath.Join(c.config.ManDir, escapedRepo, tag+".json")

	if _, err := os.Stat(manPath); err == nil {
		return manPath, nil
	}

	dir := filepath.Dir(manPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	ref, err := name.NewTag(registry + "/" + repo + ":" + tag)
	if err != nil {
		return "", err
	}

	auth := &authn.Basic{Username: creds.Username, Password: creds.Password}

	img, err := remote.Image(ref, remote.WithAuth(auth))
	if err != nil {
		return "", fmt.Errorf("failed to fetch image: %w", err)
	}

	manifest, err := img.Manifest()
	if err != nil {
		return "", err
	}

	data, err := json.Marshal(manifest)
	if err != nil {
		return "", err
	}

	if err := os.WriteFile(manPath, data, 0644); err != nil {
		return "", err
	}

	return manPath, nil
}

func (c *Cache) IndexImage(ctx context.Context, repo, tag string, layers []v1.Layer) error {
	image := EscapeRepo(repo) + ":" + tag

	if err := c.sqlite.DeleteImageLayers(ctx, image); err != nil {
		return err
	}

	for i, layer := range layers {
		digest, _ := layer.Digest()
		size, _ := layer.Size()

		if err := c.sqlite.InsertImageLayer(ctx, image, digest.String(), i+1, size); err != nil {
			return err
		}
	}

	return nil
}

func (c *Cache) GetImageLayers(ctx context.Context, repo, tag string) ([]ImageLayer, error) {
	image := EscapeRepo(repo) + ":" + tag
	return c.sqlite.GetImageLayers(ctx, image)
}

func (c *Cache) CountFilesByLayer(ctx context.Context, digest string) (int, error) {
	return c.sqlite.CountFilesByLayer(ctx, digest)
}

func (c *Cache) GetLayerBlobPath(digest string) string {
	return BlobPath(c.config.BlobDir, digest)
}

func (c *Cache) GetCachedLayerStats(ctx context.Context, repo, tag, currentHash string) ([]byte, bool) {
	image := EscapeRepo(repo) + ":" + tag
	cached, err := c.sqlite.GetLayerStatsCache(ctx, image)
	if err != nil || cached.LayerDigestHash != currentHash {
		return nil, false
	}
	return []byte(cached.ResultJSON), true
}

func (c *Cache) SetCachedLayerStats(ctx context.Context, repo, tag, digestHash string, resultJSON []byte) error {
	image := EscapeRepo(repo) + ":" + tag
	return c.sqlite.SetLayerStatsCache(ctx, image, digestHash, string(resultJSON))
}

func (c *Cache) GetCachedLayersUsage(ctx context.Context, repo string) ([]byte, bool) {
	data, err := c.sqlite.GetLayersUsageCache(ctx, repo)
	if err != nil {
		return nil, false
	}
	return data, true
}

func (c *Cache) SetCachedLayersUsage(ctx context.Context, repo string, data []byte) error {
	return c.sqlite.SetLayersUsageCache(ctx, repo, data)
}

func (c *Cache) InvalidateLayerStatsCache(ctx context.Context, repo, tag string) error {
	image := EscapeRepo(repo) + ":" + tag
	return c.sqlite.DeleteLayerStatsCache(ctx, image)
}

func (c *Cache) InvalidateLayersUsageCache(ctx context.Context, repo string) error {
	return c.sqlite.DeleteLayersUsageCache(ctx, repo)
}

func (c *Cache) Cleanup(ttl time.Duration) error {
	ctx := context.Background()
	threshold := time.Now().Add(-ttl)

	oldImages, err := c.sqlite.GetOldImages(ctx, threshold)
	if err != nil {
		return err
	}

	for _, image := range oldImages {
		parts := strings.Split(image, ":")
		if len(parts) != 2 {
			continue
		}
		repo := UnescapeRepo(parts[0])
		tag := parts[1]

		manPath := filepath.Join(c.config.ManDir, EscapeRepo(repo), tag+".json")
		os.Remove(manPath)

		if err := c.sqlite.DeleteImageLayers(ctx, image); err != nil {
			c.logger.Warnf("Failed to delete image layers from DB: %v", err)
		}
	}

	oldDigests, err := c.sqlite.GetOldFileEntries(ctx, threshold)
	if err != nil {
		return err
	}

	for _, digest := range oldDigests {
		blobPath := BlobPath(c.config.BlobDir, digest)
		os.Remove(blobPath)

		if err := c.sqlite.DeleteFileEntriesByLayer(ctx, digest); err != nil {
			c.logger.Warnf("Failed to delete file entries from DB: %v", err)
		}
	}

	oldStatsImages, err := c.sqlite.GetOldLayerStatsCaches(ctx, threshold)
	if err != nil {
		return err
	}
	for _, img := range oldStatsImages {
		if err := c.sqlite.DeleteLayerStatsCache(ctx, img); err != nil {
			c.logger.Warnf("Failed to delete layer stats cache for %s: %v", img, err)
		}
	}

	oldUsageRepos, err := c.sqlite.GetOldLayersUsageCaches(ctx, threshold)
	if err != nil {
		return err
	}
	for _, repo := range oldUsageRepos {
		if err := c.sqlite.DeleteLayersUsageCache(ctx, repo); err != nil {
			c.logger.Warnf("Failed to delete layers usage cache for %s: %v", repo, err)
		}
	}

	return nil
}

type Credentials struct {
	Username string
	Password string
}
