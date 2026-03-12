package transport

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"

	"oci-backend/internal/auth"
	"oci-backend/internal/logger"
	"oci-backend/internal/tree"
)

type Handler struct {
	service interface {
		GetTree(ctx context.Context, registryURL string, path string, params tree.TreeParams) (*tree.TreeResult, error)
		GetLayers(ctx context.Context, registryURL string, params tree.LayersByDigestParams) (*tree.LayersResult, error)
		GetManifest(ctx context.Context, registryURL, repo, tag string) (*tree.ManifestResult, error)
	}
	logger      *logger.Logger
	registryURL string
	defaultUser string
	defaultPass string
}

func NewHandler(service interface {
	GetTree(ctx context.Context, registryURL string, path string, params tree.TreeParams) (*tree.TreeResult, error)
	GetLayers(ctx context.Context, registryURL string, params tree.LayersByDigestParams) (*tree.LayersResult, error)
	GetManifest(ctx context.Context, registryURL, repo, tag string) (*tree.ManifestResult, error)
}, logger *logger.Logger, registryURL, defaultUser, defaultPass string) *Handler {
	return &Handler{
		service:     service,
		logger:      logger,
		registryURL: registryURL,
		defaultUser: defaultUser,
		defaultPass: defaultPass,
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

	registryURL := h.registryURL

	sess, ok := auth.GetSessionFromContext(ctx)
	if ok {
		registryURL = sess.Registry
	}

	h.logger.WithContext(ctx).Infof("Handler: Getting tree for path: %s, registry: %s", path, registryURL)

	result, err := h.service.GetTree(ctx, registryURL, path, params)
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

	registryURL := h.registryURL

	sess, ok := auth.GetSessionFromContext(ctx)
	if ok {
		registryURL = sess.Registry
	}

	h.logger.WithContext(ctx).Infof("Handler: Getting layers for repo: %s, digest: %s, platform: %s", repo, digest, platform)

	params := tree.LayersByDigestParams{
		Repo:     repo,
		Digest:   digest,
		Platform: platform,
	}

	result, err := h.service.GetLayers(ctx, registryURL, params)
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

	registryURL := h.registryURL

	sess, ok := auth.GetSessionFromContext(ctx)
	if ok {
		registryURL = sess.Registry
	}

	h.logger.WithContext(ctx).Infof("Handler: Getting manifest for %s:%s", repo, tag)

	result, err := h.service.GetManifest(ctx, registryURL, repo, tag)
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
