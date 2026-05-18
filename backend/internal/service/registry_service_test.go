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

func (m *mockClient) GetLayersByManifestDigest(ctx context.Context, repo, tag, platform string, includeEmptyLayers bool) (*registry.ImageInfo, *registry.ManifestInfo, error) {
	if m.err != nil {
		return nil, nil, m.err
	}
	return m.imageInfo, m.manifestInfo, nil
}

func (m *mockClient) GetLayersByDigest(ctx context.Context, registry, repo, digest string, includeEmptyLayers bool) (*registry.ImageInfo, *registry.ManifestInfo, error) {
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
	t.Log("Testing GetLayers with mock data")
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

	result, err := svc.GetLayers(context.Background(), mock, params)
	if err != nil {
		t.Fatalf("GetLayers failed: %v", err)
	}

	if result.ManifestDigest != "sha256:manifest123" {
		t.Errorf("Manifest digest mismatch: got %q, want %q", result.ManifestDigest, "sha256:manifest123")
	}

	if result.Architecture != "amd64" {
		t.Errorf("Architecture mismatch: got %q, want %q", result.Architecture, "amd64")
	}

	if len(result.Layers) != 2 {
		t.Errorf("Layer count mismatch: got %d, want 2", len(result.Layers))
	}

	if result.Layers[0].Index != 1 {
		t.Errorf("First layer index mismatch: got %d, want 1", result.Layers[0].Index)
	}

	if result.Layers[0].Digest != "sha256:abc123" {
		t.Errorf("First layer digest mismatch: got %q, want %q", result.Layers[0].Digest, "sha256:abc123")
	}

	if result.TotalSize != 3072 {
		t.Errorf("Total size mismatch: got %d, want 3072", result.TotalSize)
	}

	t.Logf("GetLayers test passed: manifest=%s, layers=%d, totalSize=%d",
		result.ManifestDigest, len(result.Layers), result.TotalSize)
}

func TestGetManifest(t *testing.T) {
	t.Log("Testing GetManifest with mock data")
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

	result, err := svc.GetManifest(context.Background(), mock, "test/repo", "v1.0")
	if err != nil {
		t.Fatalf("GetManifest failed: %v", err)
	}

	if result.Repository != "test/repo" {
		t.Errorf("Repository mismatch: got %q, want %q", result.Repository, "test/repo")
	}

	if result.Tag != "v1.0" {
		t.Errorf("Tag mismatch: got %q, want %q", result.Tag, "v1.0")
	}

	if result.Digest != "sha256:manifest123" {
		t.Errorf("Digest mismatch: got %q, want %q", result.Digest, "sha256:manifest123")
	}

	if result.LayerCount != 3 {
		t.Errorf("Layer count mismatch: got %d, want 3", result.LayerCount)
	}

	if result.Architecture != "arm64" {
		t.Errorf("Architecture mismatch: got %q, want %q", result.Architecture, "arm64")
	}

	t.Logf("GetManifest test passed: repo=%s, tag=%s, digest=%s, layers=%d",
		result.Repository, result.Tag, result.Digest, result.LayerCount)
}

func TestGetLayersError(t *testing.T) {
	t.Log("Testing GetLayers error handling")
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

	_, err := svc.GetLayers(context.Background(), mock, params)
	if err == nil {
		t.Fatal("Expected error when mock returns error, got nil")
	}

	t.Logf("GetLayersError test passed: correctly returned error: %v", err)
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
