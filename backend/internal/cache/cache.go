package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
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

func ManifestPath(manDir, digest string) string {
	if len(digest) < 9 {
		return ""
	}
	return filepath.Join(manDir, "sha256", digest[7:9], digest[9:]+".json")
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
	digest, err := c.sqlite.GetManifestDigest(ctx, repo, tag)
	if err == nil && digest != "" {
		manPath := ManifestPath(c.config.ManDir, digest)
		if _, err := os.Stat(manPath); err == nil {
			return manPath, nil
		}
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

	hash, err := img.Digest()
	if err != nil {
		return "", err
	}
	digestStr := hash.String()

	manPath := ManifestPath(c.config.ManDir, digestStr)
	if err := os.MkdirAll(filepath.Dir(manPath), 0755); err != nil {
		return "", err
	}

	if err := os.WriteFile(manPath, data, 0644); err != nil {
		return "", err
	}

	mediaType := string(manifest.MediaType)
	if err := c.sqlite.UpsertTagIndex(ctx, repo, tag, digestStr, mediaType); err != nil {
		c.logger.Warnf("Failed to index tag: %v", err)
	}

	return manPath, nil
}

func (c *Cache) IndexManifest(ctx context.Context, repo, tag, manifestDigest, mediaType string) error {
	return c.sqlite.UpsertTagIndex(ctx, repo, tag, manifestDigest, mediaType)
}

func (c *Cache) IndexManifestLayers(ctx context.Context, manifestDigest string, layers []v1.Layer) error {
	if err := c.sqlite.DeleteManifestLayers(ctx, manifestDigest); err != nil {
		return err
	}

	for i, layer := range layers {
		digest, _ := layer.Digest()
		size, _ := layer.Size()

		if err := c.sqlite.InsertManifestLayer(ctx, manifestDigest, digest.String(), i+1, size); err != nil {
			return err
		}
	}

	return nil
}

func (c *Cache) GetManifestLayers(ctx context.Context, manifestDigest string) ([]ManifestLayer, error) {
	return c.sqlite.GetManifestLayers(ctx, manifestDigest)
}

func (c *Cache) GetManifestDigest(ctx context.Context, repo, tag string) (string, error) {
	return c.sqlite.GetManifestDigest(ctx, repo, tag)
}

func (c *Cache) CountFilesByLayer(ctx context.Context, digest string) (int, error) {
	return c.sqlite.CountFilesByLayer(ctx, digest)
}

func (c *Cache) GetLayerBlobPath(digest string) string {
	return BlobPath(c.config.BlobDir, digest)
}

func (c *Cache) Cleanup(ttl time.Duration) error {
	ctx := context.Background()
	threshold := time.Now().Add(-ttl)

	oldManifests, err := c.sqlite.GetOldManifestLayers(ctx, threshold)
	if err != nil {
		return err
	}

	for _, manDigest := range oldManifests {
		manPath := ManifestPath(c.config.ManDir, manDigest)
		os.Remove(manPath)

		if err := c.sqlite.DeleteManifestLayers(ctx, manDigest); err != nil {
			c.logger.Warnf("Failed to delete manifest layers from DB: %v", err)
		}
		if err := c.sqlite.DeleteTagIndex(ctx, manDigest); err != nil {
			c.logger.Warnf("Failed to delete tag index from DB: %v", err)
		}
	}

	oldLayerDigests, err := c.sqlite.GetOldFileEntries(ctx, threshold)
	if err != nil {
		return err
	}

	for _, digest := range oldLayerDigests {
		blobPath := BlobPath(c.config.BlobDir, digest)
		os.Remove(blobPath)

		if err := c.sqlite.DeleteFileEntriesByLayer(ctx, digest); err != nil {
			c.logger.Warnf("Failed to delete file entries from DB: %v", err)
		}
	}

	return nil
}

type Credentials struct {
	Username string
	Password string
}
