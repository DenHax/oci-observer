package transport

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

// GetTree returns the registry tree at the specified path
// @Summary      Get registry tree
// @Description  Returns the registry tree at the specified path, root level when path is empty
// @Tags         tree
// @Produce      json
// @Param        path      path    string  false  "Directory path"
// @Param        page      query   int     false  "Page number"  default(1)
// @Param        page_size query   int     false  "Page size (max 100)"  default(20)
// @Param        search    query   string  false  "Search filter"
// @Success      200  {object}  tree.TreeResult
// @Failure      401  {object}  APIError
// @Failure      422  {object}  APIError
// @Failure      500  {object}  APIError
// @Failure      503  {object}  APIError
// @Router       /tree [get]
// @Router       /tree/{path} [get]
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

	search := r.URL.Query().Get("search")

	params := tree.TreeParams{Page: page, PageSize: pageSize, Search: search}

	sess, ok := auth.GetSessionFromContext(ctx)
	if !ok {
		writeUnauthorized(w)
		return
	}

	client, err := h.createClient(ctx, sess)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to create registry client: %v", err)
		writeInternalError(w)
		return
	}

	result, err := h.service.GetTree(ctx, client, path, params)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to get tree: %v", err)
		switch {
		case errors.Is(err, registry.ErrInvalidCredentials):
			writeInvalidCredentials(w)
		case errors.Is(err, registry.ErrRegistryUnavailable):
			writeRegistryUnavailable(w)
		default:
			writeInternalError(w)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// GetLayers returns layers for a given manifest digest
// @Summary      Get layers by digest
// @Description  Returns layers for a given manifest digest with optional platform filter
// @Tags         layers
// @Produce      json
// @Param        repo      path    string  true   "Repository name"
// @Param        digest    path    string  true   "Manifest digest (sha256:...)"
// @Param        platform  query   string  false  "Platform filter (e.g. linux/amd64)"
// @Success      200  {object}  tree.LayersResult
// @Failure      401  {object}  APIError
// @Failure      404  {object}  APIError
// @Failure      500  {object}  APIError
// @Failure      503  {object}  APIError
// @Router       /layers/{repo}/{digest} [get]
func (h *Handler) GetLayers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	repo := vars["repo"]
	digest := vars["digest"]
	platform := r.URL.Query().Get("platform")

	if digest == "" || repo == "" {
		writeBadRequest(w, "repo and digest parameters are required")
		return
	}

	sess, ok := auth.GetSessionFromContext(ctx)
	if !ok {
		writeUnauthorized(w)
		return
	}

	client, err := h.createClient(ctx, sess)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to create registry client: %v", err)
		writeInternalError(w)
		return
	}

	params := tree.LayersByDigestParams{Repo: repo, Digest: digest, Platform: platform}
	result, err := h.service.GetLayers(ctx, client, params)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to get layers: %v", err)
		switch {
		case errors.Is(err, registry.ErrArtifactNotFound):
			writeArtifactNotFound(w, repo, digest)
		case errors.Is(err, registry.ErrInvalidCredentials):
			writeInvalidCredentials(w)
		case errors.Is(err, registry.ErrRegistryUnavailable):
			writeRegistryUnavailable(w)
		default:
			writeInternalError(w)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// GetManifest returns manifest information for a repository tag
// @Summary      Get manifest info
// @Description  Returns manifest information for a repository tag
// @Tags         manifest
// @Produce      json
// @Param        repo  path  string  true  "Repository name"
// @Param        tag   path  string  true  "Tag name"
// @Success      200  {object}  tree.ManifestResult
// @Failure      401  {object}  APIError
// @Failure      404  {object}  APIError
// @Failure      500  {object}  APIError
// @Failure      503  {object}  APIError
// @Router       /manifest/{repo}/{tag} [get]
func (h *Handler) GetManifest(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	repo := vars["repo"]
	tag := vars["tag"]

	if repo == "" || tag == "" {
		writeBadRequest(w, "repo and tag parameters are required")
		return
	}

	sess, ok := auth.GetSessionFromContext(ctx)
	if !ok {
		writeUnauthorized(w)
		return
	}

	client, err := h.createClient(ctx, sess)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to create registry client: %v", err)
		writeInternalError(w)
		return
	}

	result, err := h.service.GetManifest(ctx, client, repo, tag)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to get manifest: %v", err)
		switch {
		case errors.Is(err, registry.ErrArtifactNotFound):
			writeArtifactNotFound(w, repo, tag)
		case errors.Is(err, registry.ErrInvalidCredentials):
			writeInvalidCredentials(w)
		case errors.Is(err, registry.ErrRegistryUnavailable):
			writeRegistryUnavailable(w)
		default:
			writeInternalError(w)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// GetArtifact returns detailed information about an artifact
// @Summary      Get artifact details
// @Description  Returns detailed information about an artifact including config, annotations, and tags
// @Tags         artifact
// @Produce      json
// @Param        repo      path   string  true   "Repository name"
// @Param        tag       path   string  true   "Tag name"
// @Param        platform  query  string  false  "Platform filter (e.g. linux/amd64)"
// @Success      200  {object}  tree.ArtifactResult
// @Failure      401  {object}  APIError
// @Failure      404  {object}  APIError
// @Failure      500  {object}  APIError
// @Failure      503  {object}  APIError
// @Router       /artifact/{repo}/{tag} [get]
func (h *Handler) GetArtifact(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	repo := vars["repo"]
	tag := vars["tag"]
	platform := r.URL.Query().Get("platform")

	if repo == "" || tag == "" {
		writeBadRequest(w, "repo and tag parameters are required")
		return
	}

	sess, ok := auth.GetSessionFromContext(ctx)
	if !ok {
		writeUnauthorized(w)
		return
	}

	client, err := h.createClient(ctx, sess)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to create registry client: %v", err)
		writeInternalError(w)
		return
	}

	h.artifactService.StartIndexing(ctx, client, repo, tag, platform)

	result, err := h.artifactService.GetArtifact(ctx, client, repo, tag, platform)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to get artifact: %v", err)
		switch {
		case errors.Is(err, registry.ErrArtifactNotFound):
			writeArtifactNotFound(w, repo, tag)
		case errors.Is(err, registry.ErrInvalidCredentials):
			writeInvalidCredentials(w)
		case errors.Is(err, registry.ErrRegistryUnavailable):
			writeRegistryUnavailable(w)
		default:
			writeInternalError(w)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// GetFilesystem returns the filesystem view of an artifact at a given layer
// @Summary      Get artifact filesystem
// @Description  Returns the filesystem view of an artifact at a given layer with filtering and pagination
// @Tags         artifact
// @Produce      json
// @Param        repo        path   string  true   "Repository name"
// @Param        tag         path   string  true   "Tag name"
// @Param        layer       query  int     false  "Layer index (1-based)"
// @Param        filter      query  string  false  "Filter by name (substring)"
// @Param        type        query  string  false  "Filter by type"  Enums(file, directory, all)
// @Param        page        query  int     false  "Page number"  default(1)
// @Param        page_size   query  int     false  "Page size"  default(50)
// @Param        mode        query  string  false  "Mode: full or diff"  Enums(full, diff)
// @Param        change_type query  string  false  "Filter by change type"  Enums(added, modified, removed)
// @Success      200  {object}  tree.FSResult
// @Failure      400  {object}  APIError
// @Failure      401  {object}  APIError
// @Failure      409  {object}  APIError
// @Failure      500  {object}  APIError
// @Failure      503  {object}  APIError
// @Router       /artifact/{repo}/{tag}/fs [get]
func (h *Handler) GetFilesystem(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	repo := vars["repo"]
	tag := vars["tag"]

	if repo == "" || tag == "" {
		writeBadRequest(w, "repo and tag parameters are required")
		return
	}

	sess, ok := auth.GetSessionFromContext(ctx)
	if !ok {
		writeUnauthorized(w)
		return
	}

	client, err := h.createClient(ctx, sess)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to create registry client: %v", err)
		writeInternalError(w)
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
		if errors.Is(err, service.ErrIndexingNotReady) {
			writeIndexingNotReady(w)
			return
		}
		switch {
		case errors.Is(err, registry.ErrInvalidCredentials):
			writeInvalidCredentials(w)
		case errors.Is(err, registry.ErrRegistryUnavailable):
			writeRegistryUnavailable(w)
		default:
			writeInternalError(w)
		}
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
		writeBadRequest(w, "repo, tag and path parameters are required")
		return
	}

	result, err := h.artifactService.GetFileContent(ctx, repo, tag, filePath, layerIndex)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to get file content: %v", err)
		if errors.Is(err, service.ErrIndexingNotReady) {
			writeIndexingNotReady(w)
			return
		}
		writeInternalError(w)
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
		writeBadRequest(w, "repo, tag and path parameters are required")
		return
	}

	data, size, err := h.artifactService.DownloadFile(ctx, repo, tag, filePath, layerIndex)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to download file: %v", err)
		if errors.Is(err, service.ErrIndexingNotReady) {
			writeIndexingNotReady(w)
			return
		}
		writeInternalError(w)
		return
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
	w.Write(data)
}

// GetLayersUsage returns layer usage across all tags in a repository
// @Summary      Get layers usage
// @Description  Returns layer usage across all tags in a repository, showing which layers are shared between tags
// @Tags         artifact
// @Produce      json
// @Param        repo  path  string  true  "Repository name"
// @Success      200  {object}  tree.LayersUsageResult
// @Failure      400  {object}  APIError
// @Failure      401  {object}  APIError
// @Failure      500  {object}  APIError
// @Failure      503  {object}  APIError
// @Router       /artifact/{repo}/layers-usage [get]
func (h *Handler) GetLayersUsage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	repo := vars["repo"]

	if repo == "" {
		writeBadRequest(w, "repo parameter is required")
		return
	}

	sess, ok := auth.GetSessionFromContext(ctx)
	if !ok {
		writeUnauthorized(w)
		return
	}

	client, err := h.createClient(ctx, sess)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to create registry client: %v", err)
		writeInternalError(w)
		return
	}

	result, err := h.artifactService.GetLayersUsage(ctx, client, repo)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to get layers usage: %v", err)
		switch {
		case errors.Is(err, registry.ErrInvalidCredentials):
			writeInvalidCredentials(w)
		case errors.Is(err, registry.ErrRegistryUnavailable):
			writeRegistryUnavailable(w)
		default:
			writeInternalError(w)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// GetLayerStats returns detailed statistics for each layer of an artifact
// @Summary      Get layer statistics
// @Description  Returns detailed statistics for each layer of an artifact, including file stats, fs stats, and top files
// @Tags         artifact
// @Produce      json
// @Param        repo  path  string  true  "Repository name"
// @Param        tag   path  string  true  "Tag name"
// @Success      200  {object}  tree.LayerStatsResult
// @Failure      400  {object}  APIError
// @Failure      401  {object}  APIError
// @Failure      500  {object}  APIError
// @Failure      503  {object}  APIError
// @Router       /artifact/{repo}/{tag}/layer-stats [get]
func (h *Handler) GetLayerStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	repo := vars["repo"]
	tag := vars["tag"]

	if repo == "" || tag == "" {
		writeBadRequest(w, "repo and tag parameters are required")
		return
	}

	sess, ok := auth.GetSessionFromContext(ctx)
	if !ok {
		writeUnauthorized(w)
		return
	}

	client, err := h.createClient(ctx, sess)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to create registry client: %v", err)
		writeInternalError(w)
		return
	}

	result, err := h.artifactService.GetLayerStats(ctx, client, repo, tag)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to get layer stats: %v", err)
		switch {
		case errors.Is(err, registry.ErrInvalidCredentials):
			writeInvalidCredentials(w)
		case errors.Is(err, registry.ErrRegistryUnavailable):
			writeRegistryUnavailable(w)
		default:
			writeInternalError(w)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// GetTags returns all tags for a repository
// @Summary      Get repository tags
// @Description  Returns all tags for a repository with digest and size information
// @Tags         artifact
// @Produce      json
// @Param        repo  path  string  true  "Repository name"
// @Success      200  {object}  tree.TagsListResult
// @Failure      400  {object}  APIError
// @Failure      401  {object}  APIError
// @Failure      500  {object}  APIError
// @Failure      503  {object}  APIError
// @Router       /artifact/{repo}/tags [get]
func (h *Handler) GetTags(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	repo := vars["repo"]

	if repo == "" {
		writeBadRequest(w, "repo parameter is required")
		return
	}

	sess, ok := auth.GetSessionFromContext(ctx)
	if !ok {
		writeUnauthorized(w)
		return
	}

	client, err := h.createClient(ctx, sess)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to create registry client: %v", err)
		writeInternalError(w)
		return
	}

	tagNames, err := client.GetTags(ctx, repo)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to get tags for %s: %v", repo, err)
		switch {
		case errors.Is(err, registry.ErrInvalidCredentials):
			writeInvalidCredentials(w)
		case errors.Is(err, registry.ErrRegistryUnavailable):
			writeRegistryUnavailable(w)
		default:
			writeInternalError(w)
		}
		return
	}

	result := tree.TagsListResult{
		Repository: repo,
		Tags:       make([]tree.TagsListItem, 0, len(tagNames)),
	}

	for _, tag := range tagNames {
		manifestInfo, err := client.GetManifestDigest(ctx, repo, tag, "")
		if err != nil {
			h.logger.WithContext(ctx).Warnf("Failed to get manifest for %s:%s: %v", repo, tag, err)
			continue
		}
		result.Tags = append(result.Tags, tree.TagsListItem{
			Name:      tag,
			Digest:    manifestInfo.Digest,
			Size:      manifestInfo.Size,
			SizeHuman: formatSizeBytes(manifestInfo.Size),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func formatSizeBytes(size int64) string {
	if size < 1024 {
		return "< 1 KB"
	}
	if size < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(size)/1024)
	}
	if size < 1024*1024*1024 {
		return fmt.Sprintf("%.1f MB", float64(size)/(1024*1024))
	}
	return fmt.Sprintf("%.1f GB", float64(size)/(1024*1024*1024))
}

func (h *Handler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/tree", h.GetTree).Methods(http.MethodGet)
	router.HandleFunc("/tree/{path:.*}", h.GetTree).Methods(http.MethodGet)
	router.HandleFunc("/layers/{repo:.*}/{digest:.*}", h.GetLayers).Methods(http.MethodGet)
	router.HandleFunc("/manifest/{repo:.*}/{tag:.*}", h.GetManifest).Methods(http.MethodGet)
	router.HandleFunc("/artifact/{repo:.*}/layers-usage", h.GetLayersUsage).Methods(http.MethodGet)
	router.HandleFunc("/artifact/{repo:.*}/tags", h.GetTags).Methods(http.MethodGet)
	router.HandleFunc("/artifact/{repo:.*}/{tag:.*}/fs", h.GetFilesystem).Methods(http.MethodGet)
	router.HandleFunc("/artifact/{repo:.*}/{tag:.*}/file", h.GetFileContent).Methods(http.MethodGet)
	router.HandleFunc("/artifact/{repo:.*}/{tag:.*}/download", h.DownloadFile).Methods(http.MethodGet)
	router.HandleFunc("/artifact/{repo:.*}/{tag:.*}/layer-stats", h.GetLayerStats).Methods(http.MethodGet)
	router.HandleFunc("/artifact/{repo:.*}/{tag:.*}", h.GetArtifact).Methods(http.MethodGet)
}
