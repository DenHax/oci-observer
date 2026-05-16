package service

import (
	"context"
	"testing"

	"oci-backend/internal/logger"
	"oci-backend/internal/registry"
	"oci-backend/internal/tree"
)

type mockClient struct {
	imageInfo    *registry.ImageInfo
	manifestInfo *registry.ManifestInfo
	err          error
}

func (m *mockClient) ListRepositories(ctx context.Context) ([]string, error) {
	return nil, nil
}

func (m *mockClient) GetTags(ctx context.Context, repo string) ([]string, error) {
	return nil, nil
}

func (m *mockClient) GetManifestSize(ctx context.Context, repo, tag string) (int64, error) {
	return 0, nil
}

func (m *mockClient) GetImageLayers(ctx context.Context, repo, tag, platform string) (*registry.ImageInfo, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.imageInfo, nil
}

func (m *mockClient) GetManifestDigest(ctx context.Context, repo, tag, platform string) (*registry.ManifestInfo, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.manifestInfo, nil
}

func (m *mockClient) GetLayersByManifestDigest(ctx context.Context, repo, tag, platform string) (*registry.ImageInfo, *registry.ManifestInfo, error) {
	if m.err != nil {
		return nil, nil, m.err
	}
	return m.imageInfo, m.manifestInfo, nil
}

func (m *mockClient) GetLayersByDigest(ctx context.Context, registry, repo, digest string) (*registry.ImageInfo, *registry.ManifestInfo, error) {
	if m.err != nil {
		return nil, nil, m.err
	}
	return m.imageInfo, m.manifestInfo, nil
}

func (m *mockClient) GetRegistry() string {
	return "mock.registry"
}

func (m *mockClient) GetCredentials() registry.Credentials {
	return registry.Credentials{Username: "test", Password: "test"}
}

func TestGetLayers(t *testing.T) {
	log := logger.New("debug", "text")

	mock := &mockClient{
		imageInfo: &registry.ImageInfo{
			Architecture: "amd64",
			OS:           "linux",
			Layers: []registry.LayerInfo{
				{
					Digest:  "sha256:abc123",
					Size:    1024,
					Command: "/bin/sh -c echo hello",
				},
				{
					Digest:  "sha256:def456",
					Size:    2048,
					Command: "/bin/sh -c npm start",
				},
			},
			TotalSize: 3072,
		},
		manifestInfo: &registry.ManifestInfo{
			Digest:       "sha256:manifest123",
			Architecture: "amd64",
			OS:           "linux",
			LayerCount:   2,
		},
	}

	svc := &registryService{
		client: mock,
		logger: log,
	}

	params := tree.LayersByDigestParams{
		Digest:   "sha256:manifest123",
		Platform: "linux/amd64",
	}

	result, err := svc.GetLayers(context.Background(), "registry.example.com", params)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if result.ManifestDigest != "sha256:manifest123" {
		t.Errorf("Expected manifest digest 'sha256:manifest123', got '%s'", result.ManifestDigest)
	}

	if result.Architecture != "amd64" {
		t.Errorf("Expected architecture 'amd64', got '%s'", result.Architecture)
	}

	if len(result.Layers) != 2 {
		t.Errorf("Expected 2 layers, got %d", len(result.Layers))
	}

	if result.Layers[0].Index != 1 {
		t.Errorf("Expected layer index 1, got %d", result.Layers[0].Index)
	}

	if result.Layers[0].Digest != "sha256:abc123" {
		t.Errorf("Expected digest 'sha256:abc123', got '%s'", result.Layers[0].Digest)
	}

	if result.TotalSize != 3072 {
		t.Errorf("Expected total size 3072, got %d", result.TotalSize)
	}
}

func TestGetManifest(t *testing.T) {
	log := logger.New("debug", "text")

	mock := &mockClient{
		manifestInfo: &registry.ManifestInfo{
			Digest:       "sha256:manifest123",
			Size:         1024,
			Architecture: "arm64",
			OS:           "linux",
			LayerCount:   3,
		},
	}

	svc := &registryService{
		client: mock,
		logger: log,
	}

	result, err := svc.GetManifest(context.Background(), "registry.example.com", "test/repo", "v1.0")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if result.Repository != "test/repo" {
		t.Errorf("Expected repository 'test/repo', got '%s'", result.Repository)
	}

	if result.Tag != "v1.0" {
		t.Errorf("Expected tag 'v1.0', got '%s'", result.Tag)
	}

	if result.Digest != "sha256:manifest123" {
		t.Errorf("Expected digest 'sha256:manifest123', got '%s'", result.Digest)
	}

	if result.LayerCount != 3 {
		t.Errorf("Expected layer count 3, got %d", result.LayerCount)
	}

	if result.Architecture != "arm64" {
		t.Errorf("Expected architecture 'arm64', got '%s'", result.Architecture)
	}
}

func TestGetLayersError(t *testing.T) {
	log := logger.New("debug", "text")

	mock := &mockClient{
		err: assertAnError(),
	}

	svc := &registryService{
		client: mock,
		logger: log,
	}

	params := tree.LayersByDigestParams{
		Digest: "sha256:manifest123",
	}

	_, err := svc.GetLayers(context.Background(), "registry.example.com", params)
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
}

func TestFormatSize(t *testing.T) {
	tests := []struct {
		input    int64
		expected string
	}{
		{0, "< 1 KB"},
		{512, "< 1 KB"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{1024 * 1024, "1.0 MB"},
		{1024 * 1024 * 5, "5.0 MB"},
		{1024 * 1024 * 1024, "1.0 GB"},
		{1024 * 1024 * 1024 * 2, "2.0 GB"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			result := formatSize(tt.input)
			if result != tt.expected {
				t.Errorf("formatSize(%d) = %s, expected %s", tt.input, result, tt.expected)
			}
		})
	}
}

func assertAnError() error {
	return &testError{}
}

type testError struct{}

func (e *testError) Error() string {
	return "test error"
}
