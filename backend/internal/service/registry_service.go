package service

import (
	"context"
	"fmt"

	"oci-backend/internal/logger"
	"oci-backend/internal/registry"
	"oci-backend/internal/tree"
)

type RegistryService interface {
	GetTree(ctx context.Context, registryURL, path string, params tree.TreeParams) (*tree.TreeResult, error)
	GetLayers(ctx context.Context, registryURL string, params tree.LayersParams) (*tree.LayersResult, error)
	GetManifest(ctx context.Context, registryURL string, params tree.LayersParams) (*tree.ManifestResult, error)
}

type registryService struct {
	client        registry.RegistryClient
	treeTraverser tree.TreeTraverser
	logger        *logger.Logger
	defaultUser   string
	defaultPass   string
}

func NewRegistryService(client registry.RegistryClient, logger *logger.Logger) RegistryService {
	return &registryService{
		client: client,
		logger: logger,
	}
}

func NewRegistryServiceWithTree(client registry.RegistryClient, treeTraverser tree.TreeTraverser, logger *logger.Logger, defaultUser, defaultPass string) RegistryService {
	return &registryService{
		client:        client,
		treeTraverser: treeTraverser,
		logger:        logger,
		defaultUser:   defaultUser,
		defaultPass:   defaultPass,
	}
}

func (s *registryService) GetTree(ctx context.Context, registryURL, treePath string, params tree.TreeParams) (*tree.TreeResult, error) {
	s.logger.WithContext(ctx).Infof("Service: Getting tree for path: %s, registry: %s", treePath, registryURL)

	if s.treeTraverser != nil {
		return s.treeTraverser.GetTree(ctx, treePath, params)
	}

	return nil, nil
}

func formatSize(size int64) string {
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

func (s *registryService) GetLayers(ctx context.Context, registryURL string, params tree.LayersParams) (*tree.LayersResult, error) {
	s.logger.WithContext(ctx).Infof("Service: Getting layers for %s:%s, platform: %s", params.Repo, params.Tag, params.Platform)

	imageInfo, manifestInfo, err := s.client.GetLayersByManifestDigest(ctx, params.Repo, params.Tag, params.Platform)
	if err != nil {
		return nil, fmt.Errorf("failed to get layers: %w", err)
	}

	layers := make([]tree.Layer, 0, len(imageInfo.Layers))
	for i, layer := range imageInfo.Layers {
		layers = append(layers, tree.Layer{
			Index:     i + 1,
			Digest:    layer.Digest,
			Size:      layer.Size,
			SizeHuman: formatSize(layer.Size),
			Command:   layer.Command,
		})
	}

	return &tree.LayersResult{
		Repository:     params.Repo,
		Tag:            params.Tag,
		ManifestDigest: manifestInfo.Digest,
		Architecture:   imageInfo.Architecture,
		OS:             imageInfo.OS,
		OSVersion:      imageInfo.OSVersion,
		Layers:         layers,
		TotalSize:      imageInfo.TotalSize,
		TotalSizeHuman: formatSize(imageInfo.TotalSize),
	}, nil
}

func (s *registryService) GetManifest(ctx context.Context, registryURL string, params tree.LayersParams) (*tree.ManifestResult, error) {
	s.logger.WithContext(ctx).Infof("Service: Getting manifest for %s:%s, platform: %s", params.Repo, params.Tag, params.Platform)

	manifestInfo, err := s.client.GetManifestDigest(ctx, params.Repo, params.Tag, params.Platform)
	if err != nil {
		return nil, fmt.Errorf("failed to get manifest: %w", err)
	}

	return &tree.ManifestResult{
		Repository:   params.Repo,
		Tag:          params.Tag,
		Digest:       manifestInfo.Digest,
		Size:         manifestInfo.Size,
		SizeHuman:    formatSize(manifestInfo.Size),
		Architecture: manifestInfo.Architecture,
		OS:           manifestInfo.OS,
		OSVersion:    manifestInfo.OSVersion,
		LayerCount:   manifestInfo.LayerCount,
	}, nil
}
