package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/sirupsen/logrus"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/types"

	"oci-backend/internal/cache"
	"oci-backend/internal/fsview"
	"oci-backend/internal/registry"
	"oci-backend/internal/tree"
)

type ArtifactService struct {
	cache  *cache.Cache
	fsview *fsview.FSView
	logger *logrus.Logger
}

func NewArtifactService(c *cache.Cache, logger *logrus.Logger) *ArtifactService {
	return &ArtifactService{
		cache:  c,
		fsview: fsview.NewFSView(c),
		logger: logger,
	}
}

func (s *ArtifactService) GetArtifact(ctx context.Context, client registry.RegistryClient, repo, tag, platform string) (*tree.ArtifactResult, error) {
	imageInfo, manifestInfo, err := client.GetLayersByManifestDigest(ctx, repo, tag, platform, true)
	if err != nil {
		return nil, fmt.Errorf("failed to get image: %w", err)
	}

	manPath, err := s.cache.EnsureManifest(ctx, getRegistry(client), getCredentials(client), repo, tag)
	if err != nil {
		return nil, fmt.Errorf("failed to ensure manifest: %w", err)
	}

	manData, _ := os.ReadFile(manPath)
	var man struct {
		Annotations map[string]string `json:"annotations"`
		Subject     string             `json:"subject"`
	}
	json.Unmarshal(manData, &man)

	var config map[string]interface{}
	if imageInfo.Config != nil {
		cfg := imageInfo.Config
		config = map[string]interface{}{
			"cmd":          cfg.Cmd,
			"entrypoint":   cfg.Entrypoint,
			"env":          cfg.Env,
			"volumes":      cfg.Volumes,
			"working_dir":  cfg.WorkingDir,
			"user":         cfg.User,
			"exposed_ports": cfg.ExposedPorts,
		}
	}

	allTags, _ := client.GetTags(ctx, repo)

	var overwrittenBytes int64
	if len(imageInfo.Layers) > 1 {
		layerDigests := make(map[string]bool)
		for i := len(imageInfo.Layers) - 1; i >= 0; i-- {
			digest := imageInfo.Layers[i].Digest
			if layerDigests[digest] {
				overwrittenBytes += imageInfo.Layers[i].Size
			} else {
				layerDigests[digest] = true
			}
		}
	}

	layerSizes := make([]int64, len(imageInfo.Layers))
	for i, l := range imageInfo.Layers {
		layerSizes[i] = l.Size
	}

	layers := make([]tree.ConfigLayer, len(imageInfo.Layers))
	for i, l := range imageInfo.Layers {
		layers[i] = tree.ConfigLayer{
			Index:     i + 1,
			Command:   l.Command,
			Size:      l.Size,
			SizeHuman: formatSize(l.Size),
			Digest:    l.Digest,
		}
	}

	totalSize := imageInfo.TotalSize

	return &tree.ArtifactResult{
		Repository:      repo,
		Tag:             tag,
		Digest:          manifestInfo.Digest,
		Size:            totalSize,
		SizeHuman:       formatSize(totalSize),
		Architecture:   imageInfo.Architecture,
		OS:              imageInfo.OS,
		OSVersion:       imageInfo.OSVersion,
		LayerCount:      manifestInfo.LayerCount,
		Config:          config,
		Annotations:    man.Annotations,
		Subject:         man.Subject,
		Tags:            allTags,
		LayerSizes:      layerSizes,
		OverwrittenBytes: overwrittenBytes,
		Layers:          layers,
	}, nil
}

func (s *ArtifactService) GetFilesystem(ctx context.Context, repo, tag string, layerIndex int, filter, fileType string, page, pageSize int, mode string) (*tree.FSResult, error) {
	result, err := s.fsview.GetFilesystem(ctx, repo, tag, layerIndex, filter, fileType, page, pageSize, mode)
	if err != nil {
		return nil, err
	}

	return &tree.FSResult{
		LayerIndex:       result.LayerIndex,
		LayerDigest:      result.LayerDigest,
		TotalFiles:       result.TotalFiles,
		TotalDirectories: result.TotalDirectories,
		TotalSize:        result.TotalSize,
		Nodes:            convertFSNodes(result.Nodes),
	}, nil
}

func convertFSNodes(nodes []*fsview.TreeNode) []*tree.FSNode {
	result := make([]*tree.FSNode, len(nodes))
	for i, n := range nodes {
		result[i] = &tree.FSNode{
			Name:       n.Name,
			Path:       n.Path,
			Type:       n.Type,
			Size:       n.Size,
			Mode:       n.Mode,
			ModeString: n.ModeString,
			Uid:        n.Uid,
			Gid:        n.Gid,
			Linkname:   n.Linkname,
			ChangeType: n.ChangeType,
			Children:   convertFSNodes(n.Children),
		}
	}
	return result
}

func (s *ArtifactService) GetFileContent(ctx context.Context, repo, tag, filePath string, layerIndex int) (*tree.FileContentResult, error) {
	result, err := s.fsview.GetFileContent(ctx, repo, tag, filePath, layerIndex)
	if err != nil {
		return nil, err
	}

	return &tree.FileContentResult{
		Path:        result.Path,
		Size:        result.Size,
		ContentType: result.ContentType,
		Data:        result.Data,
		Truncated:   result.Truncated,
	}, nil
}

func (s *ArtifactService) DownloadFile(ctx context.Context, repo, tag, filePath string, layerIndex int) (string, int64, error) {
	return s.fsview.DownloadFile(ctx, repo, tag, filePath, layerIndex)
}

func (s *ArtifactService) GetLayersUsage(ctx context.Context, client registry.RegistryClient, repo string) (*tree.LayersUsageResult, error) {
	tags, err := client.GetTags(ctx, repo)
	if err != nil {
		return nil, fmt.Errorf("failed to get tags: %w", err)
	}

	sort.Strings(tags)

	type layerInfo struct {
		digest  string
		size    int64
		command string
		usedBy  []string
	}

	layerMap := make(map[string]*layerInfo)

	for _, tag := range tags {
		imageInfo, _, err := client.GetLayersByManifestDigest(ctx, repo, tag, "", true)
		if err != nil {
			continue
		}

		for _, layer := range imageInfo.Layers {
			if info, exists := layerMap[layer.Digest]; exists {
				info.usedBy = append(info.usedBy, tag)
			} else {
				layerMap[layer.Digest] = &layerInfo{
					digest:  layer.Digest,
					size:    layer.Size,
					command: layer.Command,
					usedBy:  []string{tag},
				}
			}
		}
	}

	var layers []tree.LayerUsageItem
	index := 1
	for _, info := range layerMap {
		layers = append(layers, tree.LayerUsageItem{
			Index:   index,
			Digest:  info.digest,
			Size:    info.size,
			Command: info.command,
			UsedBy:  info.usedBy,
		})
		index++
	}

	sort.Slice(layers, func(i, j int) bool {
		return layers[i].Index < layers[j].Index
	})

	return &tree.LayersUsageResult{
		Repository: repo,
		Tags:        tags,
		Layers:      layers,
	}, nil
}

func isEmptyLayer(command string) bool {
	upperCmd := strings.ToUpper(command)
	emptyPrefixes := []string{
		"ENV ",
		"CMD ",
		"USER ",
		"ARG ",
		"LABEL ",
		"VOLUME ",
		"EXPOSE ",
		"WORKDIR ",
		"HEALTHCHECK ",
		"MAINTAINER ",
		"ONBUILD ",
		"STOPSIGNAL ",
		"SHELL ",
		"ENTRYPOINT ",
	}
	for _, prefix := range emptyPrefixes {
		if strings.HasPrefix(upperCmd, prefix) {
			return true
		}
	}
	return false
}

func (s *ArtifactService) GetLayerStats(ctx context.Context, client registry.RegistryClient, repo, tag string) (*tree.LayerStatsResult, error) {
	imageInfo, _, err := client.GetLayersByManifestDigest(ctx, repo, tag, "", true)
	if err != nil {
		return nil, err
	}

	cachedLayers, err := s.cache.GetImageLayers(ctx, repo, tag)
	if err != nil {
		return nil, err
	}

	if len(cachedLayers) == 0 {
		if err := s.EnsureAndIndexImage(ctx, client, repo, tag, ""); err != nil {
			return nil, fmt.Errorf("failed to index image: %w", err)
		}
		cachedLayers, err = s.cache.GetImageLayers(ctx, repo, tag)
		if err != nil {
			return nil, err
		}
	}

	digestMap := make(map[int]string)
	for _, l := range cachedLayers {
		digestMap[l.LayerOrder] = l.LayerDigest
	}

	var totalSize int64
	for _, layer := range imageInfo.Layers {
		if !isEmptyLayer(layer.Command) {
			totalSize += layer.Size
		}
	}

	items := make([]tree.LayerStatItem, len(imageInfo.Layers))
	for i, layer := range imageInfo.Layers {
		isEmpty := isEmptyLayer(layer.Command)

		var digest string
		var size int64

		if isEmpty {
			digest = "empty"
			size = 0
		} else {
			digest = layer.Digest
			if digest == "" {
				if cached, ok := digestMap[i+1]; ok && cached != "" {
					digest = cached
				}
			}
			if digest == "" {
				digest = "empty"
			}
			size = layer.Size
		}

		percent := 0.0
		if totalSize > 0 {
			percent = float64(size) * 100 / float64(totalSize)
		}
		items[i] = tree.LayerStatItem{
			Index:   i + 1,
			Size:    size,
			Digest:  digest,
			Percent: percent,
			Command: layer.Command,
		}
	}

	return &tree.LayerStatsResult{
		Layers:         items,
		TotalSize:      totalSize,
		TotalSizeHuman: formatSize(totalSize),
	}, nil
}

func (s *ArtifactService) EnsureAndIndexImage(ctx context.Context, client registry.RegistryClient, repo, tag, platform string) error {
	imageInfo, _, err := client.GetLayersByManifestDigest(ctx, repo, tag, platform, true)
	if err != nil {
		return fmt.Errorf("failed to get image: %w", err)
	}

	registry := getRegistry(client)
	creds := getCredentials(client)

	var layers []v1.Layer
	for _, l := range imageInfo.Layers {
		if isEmptyLayer(l.Command) {
			continue
		}
		if l.Digest == "" {
			continue
		}
		layers = append(layers, &layerAdapter{digest: l.Digest, size: l.Size})
	}

	for _, layer := range layers {
		digest, _ := layer.Digest()
		s.cache.EnsureBlob(ctx, registry, creds, repo, digest.String())
	}

	return s.cache.IndexImage(ctx, repo, tag, layers)
}

type layerAdapter struct {
	digest string
	size   int64
}

func (l *layerAdapter) Digest() (v1.Hash, error) {
	parts := strings.Split(l.digest, ":")
	if len(parts) != 2 {
		return v1.Hash{}, fmt.Errorf("invalid digest format: %s", l.digest)
	}
	return v1.Hash{
		Algorithm: parts[0],
		Hex:       parts[1],
	}, nil
}

func (l *layerAdapter) Size() (int64, error) {
	return l.size, nil
}

func (l *layerAdapter) Compressed() (io.ReadCloser, error) {
	return nil, nil
}

func (l *layerAdapter) Uncompressed() (io.ReadCloser, error) {
	return nil, nil
}

func (l *layerAdapter) DiffID() (v1.Hash, error) {
	return v1.Hash{}, nil
}

func (l *layerAdapter) MediaType() (types.MediaType, error) {
	return types.DockerLayer, nil
}

func getRegistry(client registry.RegistryClient) string {
	if r, ok := client.(interface{ GetRegistry() string }); ok {
		return r.GetRegistry()
	}
	return ""
}

func getCredentials(client registry.RegistryClient) cache.Credentials {
	if c, ok := client.(interface{ GetCredentials() registry.Credentials }); ok {
		creds := c.GetCredentials()
		return cache.Credentials{
			Username: creds.Username,
			Password: creds.Password,
		}
	}
	return cache.Credentials{}
}