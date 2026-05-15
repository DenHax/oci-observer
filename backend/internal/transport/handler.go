package transport

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"

	"oci-backend/internal/auth"
	"oci-backend/internal/logger"
	"oci-backend/internal/registry"
	"oci-backend/internal/tree"
)

type Handler struct {
	service interface {
		GetTree(ctx context.Context, client registry.RegistryClient, path string, params tree.TreeParams) (*tree.TreeResult, error)
		GetLayers(ctx context.Context, client registry.RegistryClient, params tree.LayersByDigestParams) (*tree.LayersResult, error)
		GetManifest(ctx context.Context, client registry.RegistryClient, repo, tag string) (*tree.ManifestResult, error)
	}
	logger *logger.Logger
}

func NewHandler(service interface {
	GetTree(ctx context.Context, client registry.RegistryClient, path string, params tree.TreeParams) (*tree.TreeResult, error)
	GetLayers(ctx context.Context, client registry.RegistryClient, params tree.LayersByDigestParams) (*tree.LayersResult, error)
	GetManifest(ctx context.Context, client registry.RegistryClient, repo, tag string) (*tree.ManifestResult, error)
}, logger *logger.Logger) *Handler {
	return &Handler{
		service: service,
		logger:  logger,
	}
}

func (h *Handler) GetTree(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	path := vars["path"]

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page == 0 {
		page = 1
	}

	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if pageSize == 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	params := tree.TreeParams{
		Page:     page,
		PageSize: pageSize,
	}

	sess, ok := auth.GetSessionFromContext(ctx)
	if !ok {
		http.Error(w, "session not found", http.StatusUnauthorized)
		return
	}

	// Add http:// prefix if no scheme is specified
	registryURL := sess.Registry
	if !strings.HasPrefix(registryURL, "http://") && !strings.HasPrefix(registryURL, "https://") {
		registryURL = "http://" + registryURL
	}

	// Create a new registry client per request using session credentials
	client, err := registry.NewRegistryClient(sess.Registry, registry.Credentials{
		Username: sess.Username,
		Password: sess.Password,
	}, h.logger.Logger)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to create registry client: %v", err)
		http.Error(w, "failed to create registry client", http.StatusInternalServerError)
		return
	}

	h.logger.WithContext(ctx).Infof("Handler: Getting tree for path: %s, registry: %s", path, sess.Registry)

	result, err := h.service.GetTree(ctx, client, path, params)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to get tree: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to encode response: %v", err)
	}
}

func (h *Handler) GetLayers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	repo := vars["repo"]
	digest := vars["digest"]
	platform := r.URL.Query().Get("platform")

	if digest == "" || repo == "" {
		http.Error(w, "repo and digest parameters are required", http.StatusBadRequest)
		return
	}

	sess, ok := auth.GetSessionFromContext(ctx)
	if !ok {
		http.Error(w, "session not found", http.StatusUnauthorized)
		return
	}

	// Add http:// prefix if no scheme is specified
	registryURL := sess.Registry
	if !strings.HasPrefix(registryURL, "http://") && !strings.HasPrefix(registryURL, "https://") {
		registryURL = "http://" + registryURL
	}

	// Create a new registry client per request using session credentials
	client, err := registry.NewRegistryClient(sess.Registry, registry.Credentials{
		Username: sess.Username,
		Password: sess.Password,
	}, h.logger.Logger)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to create registry client: %v", err)
		http.Error(w, "failed to create registry client", http.StatusInternalServerError)
		return
	}

	h.logger.WithContext(ctx).Infof("Handler: Getting layers for repo: %s, digest: %s, platform: %s", repo, digest, platform)

	params := tree.LayersByDigestParams{
		Repo:     repo,
		Digest:   digest,
		Platform: platform,
	}

	result, err := h.service.GetLayers(ctx, client, params)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to get layers: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to encode response: %v", err)
	}
}

func (h *Handler) GetManifest(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	repo := vars["repo"]
	tag := vars["tag"]

	if repo == "" || tag == "" {
		http.Error(w, "repo and tag parameters are required", http.StatusBadRequest)
		return
	}

	sess, ok := auth.GetSessionFromContext(ctx)
	if !ok {
		http.Error(w, "session not found", http.StatusUnauthorized)
		return
	}

	// Add http:// prefix if no scheme is specified
	registryURL := sess.Registry
	if !strings.HasPrefix(registryURL, "http://") && !strings.HasPrefix(registryURL, "https://") {
		registryURL = "http://" + registryURL
	}

	// Create a new registry client per request using session credentials
	client, err := registry.NewRegistryClient(sess.Registry, registry.Credentials{
		Username: sess.Username,
		Password: sess.Password,
	}, h.logger.Logger)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to create registry client: %v", err)
		http.Error(w, "failed to create registry client", http.StatusInternalServerError)
		return
	}

	h.logger.WithContext(ctx).Infof("Handler: Getting manifest for %s:%s", repo, tag)

	result, err := h.service.GetManifest(ctx, client, repo, tag)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to get manifest: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to encode response: %v", err)
	}
}

func (h *Handler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/tree", h.GetTree).Methods(http.MethodGet)
	router.HandleFunc("/tree/{path:.*}", h.GetTree).Methods(http.MethodGet)
	router.HandleFunc("/layers/{repo:.*}/{digest:.*}", h.GetLayers).Methods(http.MethodGet)
	router.HandleFunc("/manifest/{repo:.*}/{tag:.*}", h.GetManifest).Methods(http.MethodGet)
}
