package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"oci-backend/api/handlers"
	"oci-backend/internal/registry"

	"github.com/gorilla/mux"
)

const (
	testRegistryURL      = "zot.dhlaptop.duckdns.org"
	testRegistryUsername = "admin"
	testRegistryPassword = "admin"
)

func TestIntegration_ZotConnection(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	reg := registry.NewZotClient(testRegistryURL, testRegistryUsername, testRegistryPassword)
	ctx := context.Background()

	repos, err := reg.ListRepositories(ctx, 1, 10)
	if err != nil {
		t.Fatalf("Failed to connect to Zot registry: %v", err)
	}

	if repos == nil {
		t.Fatal("Expected non-nil response")
	}

	t.Logf("Found %d top-level nodes", len(repos.Nodes))
	for _, node := range repos.Nodes {
		t.Logf("  - %s (%s): %s, %d repos", node.Name, node.Type, node.SizeHuman, node.RepoCount)
	}
}

func TestIntegration_GetRepositoryTags(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	reg := registry.NewZotClient(testRegistryURL, testRegistryUsername, testRegistryPassword)
	ctx := context.Background()

	repos, err := reg.ListRepositories(ctx, 1, 50)
	if err != nil {
		t.Fatalf("Failed to list repositories: %v", err)
	}

	for _, node := range repos.Nodes {
		if node.Type == "repository" && len(node.Tags) > 0 {
			tags, err := reg.GetRepositoryTags(ctx, node.Path)
			if err != nil {
				t.Logf("Failed to get tags for %s: %v", node.Path, err)
				continue
			}
			t.Logf("Repository %s has %d tags: %v", node.Path, len(tags), tags)
			break
		}
	}
}

func TestIntegration_APIEndpoint(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	reg := registry.NewZotClient(testRegistryURL, testRegistryUsername, testRegistryPassword)
	handler := handlers.NewRegistryHandler(reg)

	router := mux.NewRouter()
	router.HandleFunc("/api/v1/tree", handler.GetTree).Methods("GET")

	server := httptest.NewServer(router)
	defer server.Close()

	resp, err := http.Get(fmt.Sprintf("%s/api/v1/tree?page=1&page_size=5", server.URL))
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var tree registry.TreeResponse
	if err := json.NewDecoder(resp.Body).Decode(&tree); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if tree.Page != 1 {
		t.Errorf("Expected page 1, got %d", tree.Page)
	}

	if tree.PageSize != 5 {
		t.Errorf("Expected page_size 5, got %d", tree.PageSize)
	}

	t.Logf("API returned %d nodes out of %d total", len(tree.Nodes), tree.TotalCount)
	for _, node := range tree.Nodes {
		t.Logf("  - %s (%s): %s", node.Name, node.Type, node.SizeHuman)
	}
}
