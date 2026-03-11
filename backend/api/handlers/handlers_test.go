package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"oci-backend/internal/registry"

	"github.com/gorilla/mux"
)

type mockRegistry struct {
	repos []registry.RepositoryNode
	err   error
}

func (m *mockRegistry) ListRepositories(ctx context.Context, page, pageSize int) (*registry.TreeResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	start := (page - 1) * pageSize
	if start >= len(m.repos) {
		return &registry.TreeResponse{
			Nodes:      []registry.RepositoryNode{},
			TotalCount: len(m.repos),
			Page:       page,
			PageSize:   pageSize,
			HasNext:    false,
		}, nil
	}
	end := start + pageSize
	if end > len(m.repos) {
		end = len(m.repos)
	}
	return &registry.TreeResponse{
		Nodes:      m.repos[start:end],
		TotalCount: len(m.repos),
		Page:       page,
		PageSize:   pageSize,
		HasNext:    end < len(m.repos),
	}, nil
}

func (m *mockRegistry) GetRepositoryTags(ctx context.Context, repoPath string) ([]string, error) {
	return []string{"latest", "v1.0"}, nil
}

func (m *mockRegistry) GetRepositorySize(ctx context.Context, repoPath string) (int64, error) {
	return 1024000, nil
}

func (m *mockRegistry) GetChildren(ctx context.Context, parentPath string, page, pageSize int) (*registry.TreeResponse, error) {
	if m.err != nil {
		return nil, m.err
	}

	children := []registry.RepositoryNode{
		{Name: "alpine", Type: "repository", Path: parentPath + "/alpine", Level: 1, Tags: []string{"latest"}, Size: 1024000, SizeHuman: "1.0 MB"},
		{Name: "ubuntu", Type: "repository", Path: parentPath + "/ubuntu", Level: 1, Tags: []string{"20.04", "22.04"}, Size: 2048000, SizeHuman: "2.0 MB"},
	}

	start := (page - 1) * pageSize
	if start >= len(children) {
		return &registry.TreeResponse{
			Nodes:      []registry.RepositoryNode{},
			TotalCount: len(children),
			Page:       page,
			PageSize:   pageSize,
			HasNext:    false,
		}, nil
	}

	end := start + pageSize
	if end > len(children) {
		end = len(children)
	}

	return &registry.TreeResponse{
		Nodes:      children[start:end],
		TotalCount: len(children),
		Page:       page,
		PageSize:   pageSize,
		HasNext:    end < len(children),
	}, nil
}

func TestGetTree(t *testing.T) {
	mock := &mockRegistry{
		repos: []registry.RepositoryNode{
			{Name: "alpine", Type: "repository", Path: "alpine", Tags: []string{"latest"}, Size: 1024000, SizeHuman: "1.0 MB"},
			{Name: "library", Type: "directory", Path: "library", RepoCount: 3, Size: 5000000, SizeHuman: "4.9 MB"},
		},
	}

	handler := NewRegistryHandler(mock)

	router := mux.NewRouter()
	router.HandleFunc("/api/v1/tree", handler.GetTree).Methods("GET")

	req := httptest.NewRequest("GET", "/api/v1/tree", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var response registry.TreeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if len(response.Nodes) != 2 {
		t.Errorf("expected 2 nodes, got %d", len(response.Nodes))
	}

	if response.TotalCount != 2 {
		t.Errorf("expected TotalCount 2, got %d", response.TotalCount)
	}

	if response.Page != 1 {
		t.Errorf("expected Page 1, got %d", response.Page)
	}
}

func TestGetTreeWithPagination(t *testing.T) {
	mock := &mockRegistry{
		repos: []registry.RepositoryNode{
			{Name: "a", Type: "repository", Path: "a", Size: 100, SizeHuman: "100 B"},
			{Name: "b", Type: "repository", Path: "b", Size: 200, SizeHuman: "200 B"},
			{Name: "c", Type: "repository", Path: "c", Size: 300, SizeHuman: "300 B"},
		},
	}

	handler := NewRegistryHandler(mock)

	router := mux.NewRouter()
	router.HandleFunc("/api/v1/tree", handler.GetTree).Methods("GET")

	req := httptest.NewRequest("GET", "/api/v1/tree?page=1&page_size=2", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var response registry.TreeResponse
	json.Unmarshal(w.Body.Bytes(), &response)

	if len(response.Nodes) != 2 {
		t.Errorf("expected 2 nodes, got %d", len(response.Nodes))
	}

	if !response.HasNext {
		t.Error("expected HasNext to be true")
	}
}

func TestGetTreeWithError(t *testing.T) {
	mock := &mockRegistry{
		err: context.DeadlineExceeded,
	}

	handler := NewRegistryHandler(mock)

	router := mux.NewRouter()
	router.HandleFunc("/api/v1/tree", handler.GetTree).Methods("GET")

	req := httptest.NewRequest("GET", "/api/v1/tree", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status 500, got %d", w.Code)
	}
}

func TestGetNodeChildren(t *testing.T) {
	mock := &mockRegistry{}

	handler := NewRegistryHandler(mock)

	router := mux.NewRouter()
	router.HandleFunc("/api/v1/tree/{path:.*}", handler.GetNodeChildren).Methods("GET")

	req := httptest.NewRequest("GET", "/api/v1/tree/library?page=1&page_size=10", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var response registry.TreeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if len(response.Nodes) != 2 {
		t.Errorf("expected 2 nodes, got %d", len(response.Nodes))
	}

	if response.Nodes[0].Level != 1 {
		t.Errorf("expected level 1, got %d", response.Nodes[0].Level)
	}

	if response.Nodes[0].Path != "library/alpine" {
		t.Errorf("expected path library/alpine, got %s", response.Nodes[0].Path)
	}
}
