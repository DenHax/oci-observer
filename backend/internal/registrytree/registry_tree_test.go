package registrytree

import (
	"context"
	"testing"

	"oci-backend/internal/registry"
	"oci-backend/internal/tree"
)

type mockRegistryClient struct {
	repos map[string][]string
	tags  map[string][]string
}

func (m *mockRegistryClient) ListRepositories(ctx context.Context) ([]string, error) {
	repos := make([]string, 0, len(m.repos))
	for repo := range m.repos {
		repos = append(repos, repo)
	}
	return repos, nil
}

func (m *mockRegistryClient) GetTags(ctx context.Context, repo string) ([]string, error) {
	if tags, ok := m.tags[repo]; ok {
		return tags, nil
	}
	return []string{}, nil
}

func (m *mockRegistryClient) GetManifestSize(ctx context.Context, repo, tag string) (int64, error) {
	return 0, nil
}

func (m *mockRegistryClient) GetImageLayers(ctx context.Context, repo, tag, platform string) (*registry.ImageInfo, error) {
	return nil, nil
}

func (m *mockRegistryClient) GetManifestDigest(ctx context.Context, repo, tag, platform string) (*registry.ManifestInfo, error) {
	return &registry.ManifestInfo{
		Digest: "sha256:" + tag,
		Size:   1024 * 1024, // 1 MB mock size
	}, nil
}

func (m *mockRegistryClient) GetLayersByManifestDigest(ctx context.Context, repo, tag, platform string, includeEmptyLayers bool) (*registry.ImageInfo, *registry.ManifestInfo, error) {
	return &registry.ImageInfo{
		Layers: []registry.LayerInfo{
			{Digest: "sha256:" + tag + "_layer1", Size: 512 * 1024},
			{Digest: "sha256:" + tag + "_layer2", Size: 512 * 1024},
		},
	}, &registry.ManifestInfo{
		Digest: "sha256:" + tag,
		Size:   1024 * 1024,
	}, nil
}

func (m *mockRegistryClient) GetLayersByDigest(ctx context.Context, registry, repo, digest string, includeEmptyLayers bool) (*registry.ImageInfo, *registry.ManifestInfo, error) {
	return nil, nil, nil
}

func (m *mockRegistryClient) GetRegistry() string {
	return "mock.registry"
}

func (m *mockRegistryClient) GetCredentials() registry.Credentials {
	return registry.Credentials{Username: "test", Password: "test"}
}

func TestFilterReposByPath(t *testing.T) {
	repos := []string{
		"library/alpine",
		"library/ubuntu",
		"library/nginx",
		"nixos/nix",
		"nixos/nixops",
	}

	tests := []struct {
		name     string
		treePath string
		expected []string
	}{
		{
			name:     "empty path returns all",
			treePath: "",
			expected: repos,
		},
		{
			name:     "filter by library",
			treePath: "library",
			expected: []string{"library/alpine", "library/ubuntu", "library/nginx"},
		},
		{
			name:     "filter by nixos",
			treePath: "nixos",
			expected: []string{"nixos/nix", "nixos/nixops"},
		},
		{
			name:     "non-existing path",
			treePath: "nonexistent",
			expected: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := filterReposByPath(repos, tt.treePath)
			if len(result) != len(tt.expected) {
				t.Errorf("expected %d repos, got %d", len(tt.expected), len(result))
			}
		})
	}
}

func TestExtractDirectories(t *testing.T) {
	repos := []string{
		"library/alpine",
		"library/ubuntu",
		"nixos/nix",
	}

	mockClient := &mockRegistryClient{
		tags: map[string][]string{
			"library/alpine": {"latest"},
			"library/ubuntu": {"latest"},
			"nixos/nix":      {"latest"},
		},
	}
	ctx := context.Background()

	dirs := extractDirectories(repos, "", mockClient, ctx)

	if len(dirs) != 2 {
		t.Errorf("expected 2 directories, got %d", len(dirs))
	}

	dirMap := make(map[string]bool)
	for _, d := range dirs {
		dirMap[d.Name] = true
	}

	if !dirMap["library"] {
		t.Error("expected 'library' directory")
	}
	if !dirMap["nixos"] {
		t.Error("expected 'nixos' directory")
	}
}

func TestExtractDirectoriesWithPath(t *testing.T) {
	repos := []string{
		"library/alpine",
		"library/ubuntu",
		"nixos/nix",
	}

	mockClient := &mockRegistryClient{
		tags: map[string][]string{
			"library/alpine": {"latest"},
			"library/ubuntu": {"latest"},
			"nixos/nix":      {"latest"},
		},
	}
	ctx := context.Background()

	dirs := extractDirectories(repos, "library", mockClient, ctx)

	if len(dirs) != 1 {
		t.Errorf("expected 1 directory (nixos) when filtering by library, got %d", len(dirs))
	}
}

func TestCountReposInDir(t *testing.T) {
	repos := []string{
		"library/alpine",
		"library/ubuntu",
		"library/nginx",
		"library/subdir/alpine",
		"library/subdir/debian",
		"nixos/nix",
	}

	tests := []struct {
		name     string
		dirPath  string
		expected int64
	}{
		{
			name:     "count in library (recursive)",
			dirPath:  "library",
			expected: 5,
		},
		{
			name:     "count in library/subdir",
			dirPath:  "library/subdir",
			expected: 2,
		},
		{
			name:     "count in nixos",
			dirPath:  "nixos",
			expected: 1,
		},
		{
			name:     "count in nonexistent",
			dirPath:  "nonexistent",
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := countReposInDir(repos, tt.dirPath)
			if result != tt.expected {
				t.Errorf("expected %d, got %d", tt.expected, result)
			}
		})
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

func TestExtractRepositories(t *testing.T) {
	repos := []string{
		"alpine",
		"ubuntu",
		"nix",
	}

	mockClient := &mockRegistryClient{
		tags: map[string][]string{
			"alpine": {"latest", "3.18"},
			"ubuntu": {"20.04", "22.04"},
			"nix":    {"23.05"},
		},
	}

	ctx := context.Background()
	result := extractRepositories(repos, "", mockClient, ctx)

	if len(result) != 3 {
		t.Errorf("expected 3 repositories, got %d", len(result))
	}

	for _, node := range result {
		if node.Type != tree.NodeTypeRepository {
			t.Errorf("expected repository type, got %s", node.Type)
		}
		if len(node.Tags) == 0 {
			t.Errorf("expected tags for %s", node.Name)
		}
		if node.Size == 0 {
			t.Errorf("expected size > 0 for %s, got %d", node.Name, node.Size)
		}
		if node.SizeHuman == "" {
			t.Errorf("expected size_human for %s", node.Name)
		}
		if node.ReuseCoefficient == nil {
			t.Errorf("expected reuse_coefficient for repository %s", node.Name)
		}
		if node.StorageSavingsBytes == nil {
			t.Errorf("expected storage_savings_bytes for repository %s", node.Name)
		}
	}
}

func TestExtractRepositoriesTagsHaveDigest(t *testing.T) {
	repos := []string{
		"alpine",
	}

	mockClient := &mockRegistryClient{
		tags: map[string][]string{
			"alpine": {"latest"},
		},
	}

	ctx := context.Background()
	result := extractRepositories(repos, "", mockClient, ctx)

	if len(result) != 1 {
		t.Fatalf("expected 1 repository, got %d", len(result))
	}

	node := result[0]
	if len(node.Tags) != 1 {
		t.Fatalf("expected 1 tag, got %d", len(node.Tags))
	}

	if node.Tags[0].Name != "latest" {
		t.Errorf("expected tag name 'latest', got '%s'", node.Tags[0].Name)
	}

	if node.Tags[0].Digest == "" {
		t.Error("expected digest to be set for tag")
	}

	expectedSize := int64(1024 * 1024) // mock returns 1MB per tag
	expectedTotalSize := expectedSize
	if node.Size != expectedTotalSize {
		t.Errorf("expected size %d, got %d", expectedTotalSize, node.Size)
	}
}

func TestExtractRepositoriesWithPath(t *testing.T) {
	repos := []string{
		"library/alpine",
		"library/ubuntu",
		"nixos/nix",
	}

	mockClient := &mockRegistryClient{
		tags: map[string][]string{
			"library/alpine": {"latest"},
			"library/ubuntu": {"latest"},
			"nixos/nix":      {"latest"},
		},
	}

	ctx := context.Background()
	result := extractRepositories(repos, "library", mockClient, ctx)

	if len(result) != 2 {
		t.Errorf("expected 2 repositories in library, got %d", len(result))
	}
}
