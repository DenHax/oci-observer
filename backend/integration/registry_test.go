package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"

	"oci-backend/internal/auth"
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

	handler := transport.NewHandler(svc, log, getRegistryURL(), getUsername(), getPassword())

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
	server := setupTestServer(t)
	defer server.Close()

	resp, err := http.Get(server.URL + "/health")
	if err != nil {
		t.Fatalf("Failed to call health endpoint: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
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

	sess, err := store.Create(ctx, "user1", "testuser", "testregistry", time.Hour)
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
