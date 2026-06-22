package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"

	"oci-backend/internal/auth"
	"oci-backend/internal/cache"
	"oci-backend/internal/logger"
	"oci-backend/internal/registry"
	"oci-backend/internal/registrytree"
	"oci-backend/internal/service"
	"oci-backend/internal/session"
	"oci-backend/internal/transport"
)

const (
	testRegistryURL    = "zot.dhlaptop.duckdns.org"
	testUsername       = "admin"
	testPassword       = "admin"
	testServerPort     = ":8080"
	integrationTestTag = "integration"
)

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getRegistryURL() string {
	return getEnvOrDefault("TEST_REGISTRY_URL", testRegistryURL)
}

func getUsername() string {
	return getEnvOrDefault("TEST_REGISTRY_USERNAME", testUsername)
}

func getPassword() string {
	return getEnvOrDefault("TEST_REGISTRY_PASSWORD", testPassword)
}

func setupTestServer(t *testing.T) *httptest.Server {
	log := logger.New("debug", "text")
	sessionStore := session.NewMemoryStore()

	creds := registry.Credentials{
		Username: getUsername(),
		Password: getPassword(),
	}

	client, err := registry.NewRegistryClient(getRegistryURL(), creds, log.Logger)
	if err != nil {
		t.Skipf("Failed to create registry client: %v", err)
	}

	treeTraverser := registrytree.New(client, log)
	svc := service.NewRegistryServiceWithTree(client, treeTraverser, log, getUsername(), getPassword())

	tmpDir, err := os.MkdirTemp("", "oci-test-cache-*")
	if err != nil {
		t.Skipf("Failed to create temp dir: %v", err)
	}
	t.Cleanup(func() { os.RemoveAll(tmpDir) })

	cacheCfg := &cache.Config{
		BaseDir: tmpDir,
		TTL:     30 * 24 * time.Hour,
		BlobDir: filepath.Join(tmpDir, "blobs", "sha256"),
		ManDir:  filepath.Join(tmpDir, "manifests"),
		DBPath:  filepath.Join(tmpDir, "index.db"),
	}
	cacheInstance, err := cache.NewCache(cacheCfg, log.Logger)
	if err != nil {
		t.Skipf("Failed to create cache: %v", err)
	}

	artifactSvc := service.NewArtifactService(cacheInstance, log.Logger)
	handler := transport.NewHandler(svc, artifactSvc, log)

	router := mux.NewRouter()

	authHandler := auth.NewAuthHandler(sessionStore, getRegistryURL(), getUsername(), getPassword(), log)
	router.HandleFunc("/api/v1/auth/login", authHandler.Login).Methods(http.MethodPost)
	router.HandleFunc("/api/v1/auth/logout", authHandler.Logout).Methods(http.MethodPost)
	router.HandleFunc("/api/v1/auth/status", authHandler.Status).Methods(http.MethodGet)

	apiRouter := router.PathPrefix("/api/v1").Subrouter()
	apiRouter.Use(auth.AuthMiddleware(sessionStore, log))
	handler.RegisterRoutes(apiRouter)

	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	return httptest.NewServer(router)
}

func login(t *testing.T, server *httptest.Server) string {
	loginReq := map[string]string{
		"registry": getRegistryURL(),
		"username": getUsername(),
		"password": getPassword(),
	}

	body, _ := json.Marshal(loginReq)
	resp, err := http.Post(server.URL+"/api/v1/auth/login", "application/json", strings.NewReader(string(body)))
	if err != nil {
		t.Fatalf("Failed to login: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Login failed with status: %d", resp.StatusCode)
	}

	var loginResp map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&loginResp); err != nil {
		t.Fatalf("Failed to decode login response: %v", err)
	}

	sessionID, ok := loginResp["session_id"].(string)
	if !ok {
		t.Fatal("No session_id in login response")
	}

	return sessionID
}

func TestHealth(t *testing.T) {
	t.Log("Starting health check test")
	server := setupTestServer(t)
	defer server.Close()

	t.Logf("Test server URL: %s", server.URL)
	resp, err := http.Get(server.URL + "/health")
	if err != nil {
		t.Fatalf("Failed to call health endpoint: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
	t.Log("Health check passed")
}

func TestAuthLogin(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	sessionID := login(t, server)
	if sessionID == "" {
		t.Fatal("Expected session ID, got empty string")
	}
}

func TestAuthStatus(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	sessionID := login(t, server)

	req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/v1/auth/status", nil)
	req.Header.Set("X-Session-ID", sessionID)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("Failed to call status endpoint: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var statusResp map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&statusResp); err != nil {
		t.Fatalf("Failed to decode status response: %v", err)
	}

	authenticated, ok := statusResp["authenticated"].(bool)
	if !ok || !authenticated {
		t.Error("Expected authenticated to be true")
	}
}

func TestAuthStatusNoSession(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/v1/auth/status")
	if err != nil {
		t.Fatalf("Failed to call status endpoint: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var statusResp map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&statusResp); err != nil {
		t.Fatalf("Failed to decode status response: %v", err)
	}

	authenticated, ok := statusResp["authenticated"].(bool)
	if !ok || authenticated {
		t.Error("Expected authenticated to be false")
	}
}

func TestAuthLogout(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	sessionID := login(t, server)

	req, _ := http.NewRequest(http.MethodPost, server.URL+"/api/v1/auth/logout", nil)
	req.Header.Set("X-Session-ID", sessionID)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("Failed to call logout endpoint: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	req, _ = http.NewRequest(http.MethodGet, server.URL+"/api/v1/auth/status", nil)
	req.Header.Set("X-Session-ID", sessionID)

	resp, _ = http.DefaultClient.Do(req)
	defer resp.Body.Close()

	var statusResp map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&statusResp)

	authenticated, _ := statusResp["authenticated"].(bool)
	if authenticated {
		t.Error("Expected authenticated to be false after logout")
	}
}

func TestGetTreeWithoutAuth(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/v1/tree")
	if err != nil {
		t.Fatalf("Failed to call tree endpoint: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized && resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status 401 or 404, got %d", resp.StatusCode)
	}
}

func TestGetTreeWithAuth(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	sessionID := login(t, server)

	req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/v1/tree?page=1&page_size=10", nil)
	req.Header.Set("X-Session-ID", sessionID)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to call tree endpoint: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Skipf("Registry may be empty or inaccessible, status: %d", resp.StatusCode)
	}

	var treeResp map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&treeResp); err != nil {
		t.Fatalf("Failed to decode tree response: %v", err)
	}

	if _, ok := treeResp["nodes"]; !ok {
		t.Error("Expected 'nodes' in response")
	}

	nodes := treeResp["nodes"].([]interface{})
	if len(nodes) == 0 {
		t.Error("Expected at least one node in tree")
	}

	for _, n := range nodes {
		node := n.(map[string]interface{})
		nodeType := node["type"].(string)

		if nodeType == "repository" {
			tags := node["tags"].([]interface{})
			if len(tags) == 0 {
				t.Error("Expected tags for repository node")
			}

			tag := tags[0].(map[string]interface{})
			if tag["digest"] == nil || tag["digest"] == "" {
				t.Error("Expected digest in tag")
			}

			size := int64(node["size"].(float64))
			if size == 0 {
				t.Errorf("Expected size > 0 for repository, got %d", size)
			}

			level := int(node["level"].(float64))
			if level != 0 {
				t.Errorf("Expected level 0 for root, got %d", level)
			}

			if rc, ok := node["reuse_coefficient"]; ok && rc != nil {
				rcVal := rc.(float64)
				if rcVal < 0 || rcVal > 1 {
					t.Errorf("Expected reuse_coefficient in [0,1], got %f", rcVal)
				}
			}

			if _, ok := node["storage_savings_bytes"]; !ok {
				t.Error("Expected storage_savings_bytes for repository node")
			}
		}
	}
}

func TestGetTreeChildren(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	sessionID := login(t, server)

	req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/v1/tree/nixos?page=1&page_size=10", nil)
	req.Header.Set("X-Session-ID", sessionID)

	httpClient := &http.Client{Timeout: 30 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		t.Fatalf("Failed to call tree endpoint: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Skipf("Registry may be empty or inaccessible, status: %d", resp.StatusCode)
	}

	var treeResp map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&treeResp); err != nil {
		t.Fatalf("Failed to decode tree response: %v", err)
	}

	nodes := treeResp["nodes"].([]interface{})
	if len(nodes) == 0 {
		t.Skip("No children in nixos directory")
	}

	node := nodes[0].(map[string]interface{})
	level := int(node["level"].(float64))
	if level != 1 {
		t.Errorf("Expected level 1 for nixos children, got %d", level)
	}

	if node["type"].(string) == "repository" {
		size := int64(node["size"].(float64))
		if size == 0 {
			t.Errorf("Expected size > 0 for repository, got %d", size)
		}
	}
}

func TestManifestEndpoint(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	sessionID := login(t, server)

	req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/v1/manifest/whoami/latest", nil)
	req.Header.Set("X-Session-ID", sessionID)

	httpClient := &http.Client{Timeout: 30 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		t.Fatalf("Failed to call manifest endpoint: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Skipf("Registry may be unavailable, status: %d", resp.StatusCode)
	}

	var manifestResp map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&manifestResp); err != nil {
		t.Fatalf("Failed to decode manifest response: %v", err)
	}

	if manifestResp["digest"] == nil || manifestResp["digest"] == "" {
		t.Error("Expected digest in manifest response")
	}

	if manifestResp["size"] == nil {
		t.Error("Expected size in manifest response")
	}

	size := int64(manifestResp["size"].(float64))
	if size == 0 {
		t.Errorf("Expected size > 0, got %d", size)
	}
}

func TestLayersByDigestEndpoint(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	sessionID := login(t, server)

	req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/v1/manifest/whoami/latest", nil)
	req.Header.Set("X-Session-ID", sessionID)

	httpClient := &http.Client{Timeout: 30 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		t.Fatalf("Failed to call manifest endpoint: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Skipf("Registry may be unavailable, status: %d", resp.StatusCode)
	}

	var manifestResp map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&manifestResp)

	digest := manifestResp["digest"].(string)
	repo := manifestResp["repository"].(string)

	layersReq, _ := http.NewRequest(http.MethodGet, server.URL+"/api/v1/layers/"+repo+"/"+digest, nil)
	layersReq.Header.Set("X-Session-ID", sessionID)

	layersResp, err := httpClient.Do(layersReq)
	if err != nil {
		t.Fatalf("Failed to call layers endpoint: %v", err)
	}
	defer layersResp.Body.Close()

	if layersResp.StatusCode != http.StatusOK {
		t.Fatalf("Layers endpoint failed: %d", layersResp.StatusCode)
	}

	var layersRespData map[string]interface{}
	if err := json.NewDecoder(layersResp.Body).Decode(&layersRespData); err != nil {
		t.Fatalf("Failed to decode layers response: %v", err)
	}

	layers := layersRespData["layers"].([]interface{})
	if len(layers) == 0 {
		t.Error("Expected at least one layer")
	}

	layer := layers[0].(map[string]interface{})
	if layer["digest"] == nil || layer["digest"] == "" {
		t.Error("Expected digest in layer")
	}

	if layer["size"] == nil {
		t.Error("Expected size in layer")
	}
}

func TestRegistryClientList(t *testing.T) {
	log := logger.New("debug", "text")

	creds := registry.Credentials{
		Username: getUsername(),
		Password: getPassword(),
	}

	client, err := registry.NewRegistryClient(getRegistryURL(), creds, log.Logger)
	if err != nil {
		t.Skipf("Failed to create registry client: %v", err)
	}

	ctx := context.Background()
	repos, err := client.ListRepositories(ctx)
	if err != nil {
		t.Fatalf("Failed to list repositories: %v", err)
	}

	if len(repos) == 0 {
		t.Skip("No repositories found in registry")
	}

	t.Logf("Found %d repositories", len(repos))
}

func TestRegistryClientGetTags(t *testing.T) {
	t.Skip("Skipping - requires direct access to registry without Docker Hub proxy")
	log := logger.New("debug", "text")

	creds := registry.Credentials{
		Username: getUsername(),
		Password: getPassword(),
	}

	client, err := registry.NewRegistryClient(getRegistryURL(), creds, log.Logger)
	if err != nil {
		t.Skipf("Failed to create registry client: %v", err)
	}

	ctx := context.Background()
	repos, err := client.ListRepositories(ctx)
	if err != nil {
		t.Fatalf("Failed to list repositories: %v", err)
	}

	if len(repos) == 0 {
		t.Skip("No repositories found in registry")
	}

	tags, err := client.GetTags(ctx, repos[0])
	if err != nil {
		t.Fatalf("Failed to get tags: %v", err)
	}

	if len(tags) == 0 {
		t.Skip("No tags found for first repository")
	}

	t.Logf("Repository %s has %d tags", repos[0], len(tags))
}

func TestSessionStore(t *testing.T) {
	store := session.NewMemoryStore()
	ctx := context.Background()

	sess, err := store.Create(ctx, "user1", "testuser", "testpassword", "testregistry", time.Hour)
	if err != nil {
		t.Fatalf("Failed to create session: %v", err)
	}

	if sess.ID == "" {
		t.Error("Expected non-empty session ID")
	}

	if sess.Username != "testuser" {
		t.Errorf("Expected username 'testuser', got '%s'", sess.Username)
	}

	if sess.Registry != "testregistry" {
		t.Errorf("Expected registry 'testregistry', got '%s'", sess.Registry)
	}

	retrieved, err := store.Get(ctx, sess.ID)
	if err != nil {
		t.Fatalf("Failed to get session: %v", err)
	}

	if retrieved.ID != sess.ID {
		t.Error("Retrieved session ID doesn't match")
	}

	err = store.Delete(ctx, sess.ID)
	if err != nil {
		t.Fatalf("Failed to delete session: %v", err)
	}

	_, err = store.Get(ctx, sess.ID)
	if err == nil {
		t.Error("Expected error when getting deleted session")
	}
}

func TestLayersUsageEndpoint(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	sessionID := login(t, server)

	req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/v1/artifact/traefik/layers-usage", nil)
	req.Header.Set("X-Session-ID", sessionID)

	httpClient := &http.Client{Timeout: 30 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		t.Fatalf("Failed to call layers-usage endpoint: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Skipf("Registry may be unavailable, status: %d", resp.StatusCode)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Failed to decode layers-usage response: %v", err)
	}

	if result["reuse_coefficient"] == nil {
		t.Error("Expected reuse_coefficient in layers-usage response")
	}
	rc := result["reuse_coefficient"].(float64)
	if rc < 0 || rc > 1 {
		t.Errorf("Expected reuse_coefficient in [0,1], got %f", rc)
	}
	t.Logf("reuse_coefficient: %f", rc)

	if result["storage_savings_bytes"] == nil {
		t.Error("Expected storage_savings_bytes in layers-usage response")
	}

	layers, ok := result["layers"].([]interface{})
	if !ok {
		t.Fatal("Expected layers array in response")
	}
	if len(layers) == 0 {
		t.Fatal("Expected at least one layer")
	}

	for i, l := range layers {
		layer := l.(map[string]interface{})
		coverage, ok := layer["coverage"].(float64)
		if !ok {
			t.Errorf("Layer %d: expected coverage field", i)
		}
		if coverage <= 0 || coverage > 1 {
			usedBy := layer["used_by"]
			t.Logf("Layer %d: coverage=%f used_by=%v total_tags=%d", i, coverage, usedBy, len(result["tags"].([]interface{})))
			t.Errorf("Layer %d: expected coverage in (0,1], got %f", i, coverage)
		}
	}
}

func collectFSNodes(nodes []interface{}) map[string]string {
	result := make(map[string]string)
	for _, n := range nodes {
		nodeMap, ok := n.(map[string]interface{})
		if !ok {
			continue
		}
		path, _ := nodeMap["path"].(string)
		changeType, _ := nodeMap["change_type"].(string)
		if path != "" && changeType != "" {
			result[path] = changeType
		}
		children, _ := nodeMap["children"].([]interface{})
		if len(children) > 0 {
			childResults := collectFSNodes(children)
			for k, v := range childResults {
				result[k] = v
			}
		}
	}
	return result
}

func waitForIndexing(t *testing.T, server *httptest.Server, sessionID, repo, tag string) {
	client := &http.Client{Timeout: 5 * time.Second}
	deadline := time.Now().Add(60 * time.Second)

	for time.Now().Before(deadline) {
		req, _ := http.NewRequest("GET", server.URL+"/api/v1/artifact/"+repo+"/"+tag, nil)
		req.Header.Set("X-Session-ID", sessionID)

		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("Failed to trigger indexing: %v", err)
		}
		resp.Body.Close()

		fsReq, _ := http.NewRequest("GET", server.URL+"/api/v1/artifact/"+repo+"/"+tag+"/fs?layer=1&mode=full", nil)
		fsReq.Header.Set("X-Session-ID", sessionID)

		fsResp, err := client.Do(fsReq)
		if err != nil {
			t.Fatalf("Failed to check indexing: %v", err)
		}
		fsResp.Body.Close()

		if fsResp.StatusCode == http.StatusOK {
			return
		}

		time.Sleep(500 * time.Millisecond)
	}

	t.Fatalf("Timed out waiting for indexing to complete for %s/%s", repo, tag)
}

func TestFullDiffChangeTypeMatch(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	sessionID := login(t, server)

	waitForIndexing(t, server, sessionID, "traefik", "v3.6.7")

	testCases := []struct {
		repo     string
		tag      string
		layer    int
		maxAdded int
	}{
		{"traefik", "v3.6.7", 4, 5},
		{"traefik", "v3.6.7", 3, 10},
	}

	for _, tc := range testCases {
		t.Run(tc.repo+":"+tc.tag+" layer "+string(rune('0'+tc.layer)), func(t *testing.T) {
			fullURL := server.URL + "/api/v1/artifact/" + tc.repo + "/" + tc.tag + "/fs?layer=" + string(rune('0'+tc.layer)) + "&mode=full"
			diffURL := server.URL + "/api/v1/artifact/" + tc.repo + "/" + tc.tag + "/fs?layer=" + string(rune('0'+tc.layer)) + "&mode=diff"

			fullReq, _ := http.NewRequest("GET", fullURL, nil)
			fullReq.Header.Set("X-Session-ID", sessionID)
			fullResp, err := http.DefaultClient.Do(fullReq)
			if err != nil {
				t.Fatalf("Failed to get full: %v", err)
			}
			defer fullResp.Body.Close()

			var fullResult map[string]interface{}
			if err := json.NewDecoder(fullResp.Body).Decode(&fullResult); err != nil {
				t.Fatalf("Failed to decode full response: %v", err)
			}

			diffReq, _ := http.NewRequest("GET", diffURL, nil)
			diffReq.Header.Set("X-Session-ID", sessionID)
			diffResp, err := http.DefaultClient.Do(diffReq)
			if err != nil {
				t.Fatalf("Failed to get diff: %v", err)
			}
			defer diffResp.Body.Close()

			var diffResult map[string]interface{}
			if err := json.NewDecoder(diffResp.Body).Decode(&diffResult); err != nil {
				t.Fatalf("Failed to decode diff response: %v", err)
			}

			fullNodes, _ := fullResult["nodes"].([]interface{})
			diffNodes, _ := diffResult["nodes"].([]interface{})

			fullChangeTypes := collectFSNodes(fullNodes)
			diffChangeTypes := collectFSNodes(diffNodes)

			if len(diffChangeTypes) > tc.maxAdded {
				t.Logf("Diff has %d changes, expected max %d", len(diffChangeTypes), tc.maxAdded)
			}

			for path, diffType := range diffChangeTypes {
				if fullType, exists := fullChangeTypes[path]; !exists {
					t.Errorf("Path %s has change_type in diff but not in full", path)
				} else if fullType != diffType {
					t.Errorf("Path %s: diff=%s, full=%s", path, diffType, fullType)
				}
			}

			for path, fullType := range fullChangeTypes {
				if fullType == "added" || fullType == "modified" || fullType == "removed" {
					if diffType, exists := diffChangeTypes[path]; !exists {
						t.Errorf("Path %s has change_type in full but not in diff", path)
					} else if diffType != fullType {
						t.Errorf("Path %s: full=%s, diff=%s", path, fullType, diffType)
					}
				}
			}

			t.Logf("Full has %d changed files, diff has %d changed files", len(fullChangeTypes), len(diffChangeTypes))
		})
	}
}
