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
	"oci-backend/internal/service"
	"oci-backend/internal/session"
	"oci-backend/internal/tree"
)

type Handler struct {
	service interface {
		GetTree(ctx context.Context, client registry.RegistryClient, path string, params tree.TreeParams) (*tree.TreeResult, error)
		GetLayers(ctx context.Context, client registry.RegistryClient, params tree.LayersByDigestParams) (*tree.LayersResult, error)
		GetManifest(ctx context.Context, client registry.RegistryClient, repo, tag string) (*tree.ManifestResult, error)
	}
	artifactService *service.ArtifactService
	logger          *logger.Logger
}

func NewHandler(service interface {
	GetTree(ctx context.Context, client registry.RegistryClient, path string, params tree.TreeParams) (*tree.TreeResult, error)
	GetLayers(ctx context.Context, client registry.RegistryClient, params tree.LayersByDigestParams) (*tree.LayersResult, error)
	GetManifest(ctx context.Context, client registry.RegistryClient, repo, tag string) (*tree.ManifestResult, error)
}, artifactService *service.ArtifactService, logger *logger.Logger) *Handler {
	return &Handler{
		service:         service,
		artifactService: artifactService,
		logger:          logger,
	}
}

func (h *Handler) createClient(ctx context.Context, sess *session.Session) (registry.RegistryClient, error) {
	registryURL := sess.Registry
	if !strings.HasPrefix(registryURL, "http://") && !strings.HasPrefix(registryURL, "https://") {
		registryURL = "https://" + registryURL
	}

	return registry.NewRegistryClient(registryURL, registry.Credentials{
		Username: sess.Username,
		Password: sess.Password,
	}, h.logger.Logger)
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

	params := tree.TreeParams{Page: page, PageSize: pageSize}

	sess, ok := auth.GetSessionFromContext(ctx)
	if !ok {
		http.Error(w, "session not found", http.StatusUnauthorized)
		return
	}

	client, err := h.createClient(ctx, sess)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to create registry client: %v", err)
		http.Error(w, "failed to create registry client", http.StatusInternalServerError)
		return
	}

	result, err := h.service.GetTree(ctx, client, path, params)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to get tree: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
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

	client, err := h.createClient(ctx, sess)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to create registry client: %v", err)
		http.Error(w, "failed to create registry client", http.StatusInternalServerError)
		return
	}

	params := tree.LayersByDigestParams{Repo: repo, Digest: digest, Platform: platform}
	result, err := h.service.GetLayers(ctx, client, params)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to get layers: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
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

	client, err := h.createClient(ctx, sess)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to create registry client: %v", err)
		http.Error(w, "failed to create registry client", http.StatusInternalServerError)
		return
	}

	result, err := h.service.GetManifest(ctx, client, repo, tag)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to get manifest: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *Handler) GetArtifact(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	repo := vars["repo"]
	tag := vars["tag"]
	platform := r.URL.Query().Get("platform")

	if repo == "" || tag == "" {
		http.Error(w, "repo and tag parameters are required", http.StatusBadRequest)
		return
	}

	sess, ok := auth.GetSessionFromContext(ctx)
	if !ok {
		http.Error(w, "session not found", http.StatusUnauthorized)
		return
	}

	client, err := h.createClient(ctx, sess)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to create registry client: %v", err)
		http.Error(w, "failed to create registry client", http.StatusInternalServerError)
		return
	}

	h.artifactService.StartIndexing(ctx, client, repo, tag, platform)

	result, err := h.artifactService.GetArtifact(ctx, client, repo, tag, platform)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to get artifact: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *Handler) GetFilesystem(w http.ResponseWriter, r *http.Request) {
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

	client, err := h.createClient(ctx, sess)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to create registry client: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	layerIndex, _ := strconv.Atoi(r.URL.Query().Get("layer"))
	filter := r.URL.Query().Get("filter")
	fileType := r.URL.Query().Get("type")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	mode := r.URL.Query().Get("mode")
	changeTypeFilter := r.URL.Query().Get("change_type")

	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = 50
	}
	if mode == "" {
		mode = "full"
	}

	result, err := h.artifactService.GetFilesystem(ctx, client, repo, tag, layerIndex, filter, fileType, page, pageSize, mode, changeTypeFilter)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to get filesystem: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *Handler) GetFileContent(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	repo := vars["repo"]
	tag := vars["tag"]
	filePath := r.URL.Query().Get("path")
	layerIndex, _ := strconv.Atoi(r.URL.Query().Get("layer"))

	if repo == "" || tag == "" || filePath == "" {
		http.Error(w, "repo, tag and path parameters are required", http.StatusBadRequest)
		return
	}

	result, err := h.artifactService.GetFileContent(ctx, repo, tag, filePath, layerIndex)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to get file content: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if result.ContentType == "text" {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write(result.Data)
		return
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Write(result.Data)
}

func (h *Handler) DownloadFile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	repo := vars["repo"]
	tag := vars["tag"]
	filePath := r.URL.Query().Get("path")
	layerIndex, _ := strconv.Atoi(r.URL.Query().Get("layer"))

	if repo == "" || tag == "" || filePath == "" {
		http.Error(w, "repo, tag and path parameters are required", http.StatusBadRequest)
		return
	}

	data, size, err := h.artifactService.DownloadFile(ctx, repo, tag, filePath, layerIndex)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to download file: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
	w.Write(data)
}

func (h *Handler) GetLayersUsage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	repo := vars["repo"]

	if repo == "" {
		http.Error(w, "repo parameter is required", http.StatusBadRequest)
		return
	}

	sess, ok := auth.GetSessionFromContext(ctx)
	if !ok {
		http.Error(w, "session not found", http.StatusUnauthorized)
		return
	}

	client, err := h.createClient(ctx, sess)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to create registry client: %v", err)
		http.Error(w, "failed to create registry client", http.StatusInternalServerError)
		return
	}

	result, err := h.artifactService.GetLayersUsage(ctx, client, repo)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to get layers usage: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *Handler) GetLayerStats(w http.ResponseWriter, r *http.Request) {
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

	client, err := h.createClient(ctx, sess)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to create registry client: %v", err)
		http.Error(w, "failed to create registry client", http.StatusInternalServerError)
		return
	}

	result, err := h.artifactService.GetLayerStats(ctx, client, repo, tag)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to get layer stats: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *Handler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/tree", h.GetTree).Methods(http.MethodGet)
	router.HandleFunc("/tree/{path:.*}", h.GetTree).Methods(http.MethodGet)
	router.HandleFunc("/layers/{repo:.*}/{digest:.*}", h.GetLayers).Methods(http.MethodGet)
	router.HandleFunc("/manifest/{repo:.*}/{tag:.*}", h.GetManifest).Methods(http.MethodGet)
	router.HandleFunc("/artifact/{repo:.*}/layers-usage", h.GetLayersUsage).Methods(http.MethodGet)
	router.HandleFunc("/artifact/{repo:.*}/{tag:.*}/fs", h.GetFilesystem).Methods(http.MethodGet)
	router.HandleFunc("/artifact/{repo:.*}/{tag:.*}/file", h.GetFileContent).Methods(http.MethodGet)
	router.HandleFunc("/artifact/{repo:.*}/{tag:.*}/download", h.DownloadFile).Methods(http.MethodGet)
	router.HandleFunc("/artifact/{repo:.*}/{tag:.*}/layer-stats", h.GetLayerStats).Methods(http.MethodGet)
	router.HandleFunc("/artifact/{repo:.*}/{tag:.*}", h.GetArtifact).Methods(http.MethodGet)
}
