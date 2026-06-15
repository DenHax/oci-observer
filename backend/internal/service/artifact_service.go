package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"sync"

	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/types"
	"github.com/sirupsen/logrus"
	"golang.org/x/sync/errgroup"

	"oci-backend/internal/cache"
	"oci-backend/internal/fsview"
	"oci-backend/internal/registry"
	"oci-backend/internal/tree"
)

var ErrIndexingNotReady = errors.New("indexing not ready")

type ArtifactService struct {
	cache    *cache.Cache
	fsview   *fsview.FSView
	logger   *logrus.Logger
	indexing sync.Map
}

func NewArtifactService(c *cache.Cache, logger *logrus.Logger) *ArtifactService {
	return &ArtifactService{
		cache:  c,
		fsview: fsview.NewFSView(c),
		logger: logger,
	}
}

func (s *ArtifactService) StartIndexing(ctx context.Context, client registry.RegistryClient, repo, tag, platform string) {
	key := cache.EscapeRepo(repo) + ":" + tag

	cachedLayers, err := s.cache.GetImageLayers(ctx, repo, tag)
	if err == nil && len(cachedLayers) > 0 {
		return
	}

	if _, loaded := s.indexing.LoadOrStore(key, true); loaded {
		return
	}

	go func() {
		defer s.indexing.Delete(key)
		if err := s.ensureAndIndexImage(context.Background(), client, repo, tag, platform); err != nil {
			s.logger.Errorf("Background indexing failed for %s: %v", key, err)
		}
	}()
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
		Subject     string            `json:"subject"`
	}
	json.Unmarshal(manData, &man)

	var config map[string]interface{}
	if imageInfo.Config != nil {
		cfg := imageInfo.Config
		config = map[string]interface{}{
			"cmd":           cfg.Cmd,
			"entrypoint":    cfg.Entrypoint,
			"env":           cfg.Env,
			"volumes":       cfg.Volumes,
			"working_dir":   cfg.WorkingDir,
			"user":          cfg.User,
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

	indexingKey := cache.EscapeRepo(repo) + ":" + tag
	indexingStatus := "not_started"
	var totalFileCount int
	if _, loading := s.indexing.Load(indexingKey); loading {
		indexingStatus = "indexing"
	} else if cachedLayers, err := s.cache.GetImageLayers(ctx, repo, tag); err == nil && len(cachedLayers) > 0 {
		indexingStatus = "ready"
		for _, cl := range cachedLayers {
			if cl.LayerDigest == "" {
				continue
			}
			if count, err := s.cache.CountFilesByLayer(ctx, cl.LayerDigest); err == nil {
				totalFileCount += count
			}
		}
	}

	return &tree.ArtifactResult{
		Repository:       repo,
		Tag:              tag,
		Digest:           manifestInfo.Digest,
		Size:             totalSize,
		SizeHuman:        formatSize(totalSize),
		Architecture:     imageInfo.Architecture,
		OS:               imageInfo.OS,
		OSVersion:        imageInfo.OSVersion,
		LayerCount:       manifestInfo.LayerCount,
		Config:           config,
		Annotations:      man.Annotations,
		Subject:          man.Subject,
		Tags:             allTags,
		LayerSizes:       layerSizes,
		TotalFileCount:   totalFileCount,
		OverwrittenBytes: overwrittenBytes,
		Layers:           layers,
		IndexingStatus:   indexingStatus,
	}, nil
}

func (s *ArtifactService) GetFilesystem(ctx context.Context, client registry.RegistryClient, repo, tag string, layerIndex int, filter, fileType string, page, pageSize int, mode string, changeTypeFilter string) (*tree.FSResult, error) {
	imageInfo, _, err := client.GetLayersByManifestDigest(ctx, repo, tag, "", true)
	if err != nil {
		return nil, fmt.Errorf("failed to get image info: %w", err)
	}

	cachedLayers, err := s.cache.GetImageLayers(ctx, repo, tag)
	if err != nil || len(cachedLayers) == 0 {
		s.StartIndexing(ctx, client, repo, tag, "")
		return nil, fmt.Errorf("%w: image is being indexed, try again later", ErrIndexingNotReady)
	}

	if layerIndex > 0 && layerIndex <= len(imageInfo.Layers) && isEmptyLayer(imageInfo.Layers[layerIndex-1].Command) {
		return &tree.FSResult{
			LayerIndex:  layerIndex,
			LayerDigest: "",
			Nodes:       []*tree.FSNode{},
		}, nil
	}

	realLayerIndex := mapToRealLayer(imageInfo.Layers, layerIndex)

	result, err := s.fsview.GetFilesystem(ctx, repo, tag, realLayerIndex, filter, fileType, page, pageSize, mode, changeTypeFilter)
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

func mapToRealLayer(layers []registry.LayerInfo, requestedIndex int) int {
	if requestedIndex <= 0 {
		return 1
	}

	realIndex := 0
	for i := 0; i < requestedIndex && i < len(layers); i++ {
		if !isEmptyLayer(layers[i].Command) {
			realIndex++
		}
	}

	if realIndex == 0 {
		realIndex = 1
	}

	return realIndex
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

func (s *ArtifactService) DownloadFile(ctx context.Context, repo, tag, filePath string, layerIndex int) ([]byte, int64, error) {
	return s.fsview.DownloadFile(ctx, repo, tag, filePath, layerIndex)
}

func (s *ArtifactService) GetLayersUsage(ctx context.Context, client registry.RegistryClient, repo string) (*tree.LayersUsageResult, error) {
	if cached, ok := s.cache.GetCachedLayersUsage(ctx, repo); ok {
		var result tree.LayersUsageResult
		if err := json.Unmarshal(cached, &result); err == nil {
			return &result, nil
		}
	}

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

	var (
		mu       sync.Mutex
		layerMap = make(map[string]*layerInfo)
	)

	g, gCtx := errgroup.WithContext(ctx)
	sem := make(chan struct{}, 5)

	for _, tag := range tags {
		tag := tag
		g.Go(func() error {
			sem <- struct{}{}
			defer func() { <-sem }()

			imageInfo, _, err := client.GetLayersByManifestDigest(gCtx, repo, tag, "", true)
			if err != nil {
				return nil
			}

			mu.Lock()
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
			mu.Unlock()

			return nil
		})
	}

	_ = g.Wait()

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

	result := &tree.LayersUsageResult{
		Repository: repo,
		Tags:       tags,
		Layers:     layers,
	}

	if data, err := json.Marshal(result); err == nil {
		s.cache.SetCachedLayersUsage(ctx, repo, data)
	}

	return result, nil
}

func isEmptyLayer(command string) bool {
	upperCmd := strings.ToUpper(command)

	// OCI manifest format: "/bin/sh -c #(nop) ARG RELEASE"
	// Extract the instruction after #(nop) if present
	if nopIdx := strings.Index(upperCmd, "#(NOP)"); nopIdx >= 0 {
		upperCmd = strings.TrimSpace(upperCmd[nopIdx+6:])
	}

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

func layerDigestHash(layers []registry.LayerInfo) string {
	h := sha256.New()
	for _, l := range layers {
		if l.Digest != "" {
			h.Write([]byte(l.Digest))
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

func (s *ArtifactService) GetLayerStats(ctx context.Context, client registry.RegistryClient, repo, tag string) (*tree.LayerStatsResult, error) {
	imageInfo, _, err := client.GetLayersByManifestDigest(ctx, repo, tag, "", true)
	if err != nil {
		return nil, err
	}

	digestHash := layerDigestHash(imageInfo.Layers)

	if cached, ok := s.cache.GetCachedLayerStats(ctx, repo, tag, digestHash); ok {
		var result tree.LayerStatsResult
		if err := json.Unmarshal(cached, &result); err == nil {
			return &result, nil
		}
	}

	cachedLayers, err := s.cache.GetImageLayers(ctx, repo, tag)
	if err != nil {
		return nil, err
	}

	if len(cachedLayers) == 0 {
		s.StartIndexing(ctx, client, repo, tag, "")
		return nil, fmt.Errorf("%w: image is being indexed, try again later", ErrIndexingNotReady)
	}

	result := s.computeLayerStats(ctx, repo, tag, imageInfo, cachedLayers)

	if data, err := json.Marshal(result); err == nil {
		s.cache.SetCachedLayerStats(ctx, repo, tag, digestHash, data)
	}

	return result, nil
}

func (s *ArtifactService) computeLayerStats(ctx context.Context, repo, tag string, imageInfo *registry.ImageInfo, cachedLayers []cache.ImageLayer) *tree.LayerStatsResult {
	nonEmptyCachedLayers := make([]cache.ImageLayer, 0, len(cachedLayers))
	for _, l := range cachedLayers {
		if l.LayerDigest != "" {
			nonEmptyCachedLayers = append(nonEmptyCachedLayers, l)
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
	realLayerIndex := 0
	image := cache.EscapeRepo(repo) + ":" + tag

	for i, layer := range imageInfo.Layers {
		isEmpty := isEmptyLayer(layer.Command)

		var digest string
		var size int64
		var fileStats *tree.LayerFileStats
		var fsStats *tree.LayerFileStats
		var unarchivedFsSize int64
		var topFiles []tree.FileSizeEntry

		if isEmpty {
			digest = "empty"
			size = 0
		} else {
			realLayerIndex++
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

			stats, err := s.computeLayerFileStats(ctx, repo, tag, realLayerIndex)
			if err == nil {
				fileStats = stats
			}

			cumulativeFiles, cumErr := s.fsview.GetOrBuildCumulative(ctx, image, nonEmptyCachedLayers, realLayerIndex)
			if cumErr == nil {
				prevCumulative, prevErr := s.fsview.GetOrBuildCumulative(ctx, image, nonEmptyCachedLayers, realLayerIndex-1)
				prevFiles := cumulativeFiles
				if prevErr == nil {
					prevFiles = prevCumulative
				}

				diff := fsview.ComputeDiff(prevFiles, cumulativeFiles)

				totalFiles := 0
				for _, f := range cumulativeFiles {
					if f.Type != fsview.FileTypeDirectory {
						totalFiles++
					}
				}
				fsStats = diffResultToLayerFileStats(diff, totalFiles)

				topFiles = getTopFilesFromFiles(cumulativeFiles, 10)

				unarchivedFsSize = cumulativeFsSize(cumulativeFiles)
			} else {
				unarchivedFsSize, _ = s.computeUnarchivedFsSize(ctx, repo, tag, realLayerIndex)
			}
		}

		percent := 0.0
		if totalSize > 0 {
			percent = float64(size) * 100 / float64(totalSize)
		}
		items[i] = tree.LayerStatItem{
			Index:            i + 1,
			Size:             size,
			Digest:           digest,
			Percent:          percent,
			Command:          layer.Command,
			FileStats:        fileStats,
			FsStats:          fsStats,
			UnarchivedFsSize: unarchivedFsSize,
			TopFiles:         topFiles,
		}
	}

	return &tree.LayerStatsResult{
		Layers:         items,
		TotalSize:      totalSize,
		TotalSizeHuman: formatSize(totalSize),
	}
}

func (s *ArtifactService) precomputeAndCacheLayerStats(ctx context.Context, client registry.RegistryClient, repo, tag string) {
	imageInfo, _, err := client.GetLayersByManifestDigest(ctx, repo, tag, "", true)
	if err != nil {
		s.logger.Warnf("Failed to get image info for precomputing stats: %v", err)
		return
	}

	cachedLayers, err := s.cache.GetImageLayers(ctx, repo, tag)
	if err != nil || len(cachedLayers) == 0 {
		return
	}

	digestHash := layerDigestHash(imageInfo.Layers)

	result := s.computeLayerStats(ctx, repo, tag, imageInfo, cachedLayers)

	if data, err := json.Marshal(result); err == nil {
		if err := s.cache.SetCachedLayerStats(ctx, repo, tag, digestHash, data); err != nil {
			s.logger.Warnf("Failed to cache layer stats for %s/%s: %v", repo, tag, err)
		}
	}
}

func getTopFilesFromFiles(files []fsview.FileInfo, n int) []tree.FileSizeEntry {
	sorted := make([]fsview.FileInfo, 0, len(files))
	for _, f := range files {
		if f.Type != fsview.FileTypeDirectory {
			sorted = append(sorted, f)
		}
	}

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Size > sorted[j].Size
	})

	if n > len(sorted) {
		n = len(sorted)
	}

	result := make([]tree.FileSizeEntry, n)
	for i := 0; i < n; i++ {
		result[i] = tree.FileSizeEntry{
			Rank:      i + 1,
			Path:      sorted[i].Path,
			Size:      sorted[i].Size,
			SizeHuman: formatSize(sorted[i].Size),
		}
	}
	return result
}

func diffResultToLayerFileStats(diff *fsview.DiffResult, totalFiles int) *tree.LayerFileStats {
	addedFiles := len(diff.Added)
	modifiedFiles := len(diff.Modified)
	removedFiles := len(diff.Removed)

	var writtenBytes int64
	for _, f := range diff.Added {
		writtenBytes += f.Size
	}

	var overwrittenBytes int64
	for _, f := range diff.Modified {
		overwrittenBytes += f.Size
	}

	var deletedBytes int64
	for _, f := range diff.Removed {
		deletedBytes += f.Size
	}

	return &tree.LayerFileStats{
		TotalFiles:       totalFiles,
		AddedFiles:       addedFiles,
		ModifiedFiles:    modifiedFiles,
		RemovedFiles:     removedFiles,
		WrittenBytes:     writtenBytes,
		OverwrittenBytes: overwrittenBytes,
		DeletedBytes:     deletedBytes,
	}
}

func (s *ArtifactService) computeLayerFileStats(ctx context.Context, repo, tag string, layerIndex int) (*tree.LayerFileStats, error) {
	allLayers, err := s.cache.GetImageLayers(ctx, repo, tag)
	if err != nil {
		return nil, err
	}

	var layers []cache.ImageLayer
	for _, l := range allLayers {
		if l.LayerDigest != "" {
			layers = append(layers, l)
		}
	}

	if layerIndex < 1 || layerIndex > len(layers) {
		layerIndex = len(layers)
	}

	currentLayer := layers[layerIndex-1]
	currentFiles, err := s.fsview.GetLayerFiles(ctx, currentLayer)
	if err != nil {
		return nil, err
	}
	currentFiles = fsview.MergeFiles(currentFiles)

	currentMap := make(map[string]fsview.FileInfo)
	for _, f := range currentFiles {
		currentMap[f.Path] = f
	}

	var previousFiles []fsview.FileInfo
	if layerIndex > 1 {
		prevLayer := layers[layerIndex-2]
		prevFiles, err := s.fsview.GetLayerFiles(ctx, prevLayer)
		if err == nil {
			previousFiles = fsview.MergeFiles(prevFiles)
		}
	}

	prevMap := make(map[string]fsview.FileInfo)
	for _, f := range previousFiles {
		prevMap[f.Path] = f
	}

	addedFiles := 0
	modifiedFiles := 0
	removedFiles := 0
	var writtenBytes int64
	var overwrittenBytes int64
	var deletedBytes int64

	for path, currFile := range currentMap {
		if prevFile, exists := prevMap[path]; exists {
			if prevFile.Size != currFile.Size || prevFile.Mode != currFile.Mode {
				modifiedFiles++
				overwrittenBytes += currFile.Size - prevFile.Size
			}
		} else {
			addedFiles++
			writtenBytes += currFile.Size
		}
	}

	for path, prevFile := range prevMap {
		if _, exists := currentMap[path]; !exists {
			removedFiles++
			deletedBytes += prevFile.Size
		}
	}

	totalFiles := len(currentFiles)

	return &tree.LayerFileStats{
		TotalFiles:       totalFiles,
		AddedFiles:       addedFiles,
		ModifiedFiles:    modifiedFiles,
		RemovedFiles:     removedFiles,
		WrittenBytes:     writtenBytes,
		OverwrittenBytes: overwrittenBytes,
		DeletedBytes:     deletedBytes,
	}, nil
}

func cumulativeFsSize(files []fsview.FileInfo) int64 {
	var totalSize int64
	for _, f := range files {
		if f.Type != fsview.FileTypeDirectory {
			totalSize += f.Size
		}
	}
	return totalSize
}

func (s *ArtifactService) computeUnarchivedFsSize(ctx context.Context, repo, tag string, layerIndex int) (int64, error) {
	allLayers, err := s.cache.GetImageLayers(ctx, repo, tag)
	if err != nil {
		return 0, err
	}

	var layers []cache.ImageLayer
	for _, l := range allLayers {
		if l.LayerDigest != "" {
			layers = append(layers, l)
		}
	}

	if layerIndex < 1 || layerIndex > len(layers) {
		layerIndex = len(layers)
	}

	var files []fsview.FileInfo
	for i := 0; i < layerIndex; i++ {
		layerFiles, err := s.fsview.GetLayerFiles(ctx, layers[i])
		if err != nil {
			return 0, fmt.Errorf("failed to extract files from layer %d: %w", i+1, err)
		}
		files = append(files, layerFiles...)
	}
	files = fsview.MergeFiles(files)

	var totalSize int64
	for _, f := range files {
		if f.Type != fsview.FileTypeDirectory {
			totalSize += f.Size
		}
	}

	return totalSize, nil
}

func (s *ArtifactService) indexLayerFiles(ctx context.Context, layerDigest string) error {
	blobPath := s.cache.GetLayerBlobPath(layerDigest)
	if _, err := os.Stat(blobPath); err != nil {
		return fmt.Errorf("blob not found: %w", err)
	}

	existing, err := s.cache.SQLite().GetFilesByLayer(ctx, layerDigest)
	if err != nil {
		return err
	}
	if len(existing) > 0 {
		return nil
	}

	extractedFiles, err := fsview.ExtractFilesFromFile(blobPath)
	if err != nil {
		return fmt.Errorf("failed to extract files: %w", err)
	}

	entries := make([]cache.FileEntryInput, len(extractedFiles))
	for i, f := range extractedFiles {
		entries[i] = cache.FileEntryInput{
			Path:     f.Path,
			FileType: f.Type,
			Size:     f.Size,
			Mode:     f.Mode,
			Linkname: f.Linkname,
			Uid:      f.Uid,
			Gid:      f.Gid,
		}
	}
	if err := s.cache.SQLite().InsertFileEntriesBatch(ctx, layerDigest, entries); err != nil {
		return fmt.Errorf("failed to batch insert file entries: %w", err)
	}

	return nil
}

func (s *ArtifactService) ensureAndIndexImage(ctx context.Context, client registry.RegistryClient, repo, tag, platform string) error {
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
		blobPath, err := s.cache.EnsureBlob(ctx, registry, creds, repo, digest.String())
		if err != nil {
			s.logger.Warnf("failed to ensure blob %s: %v", digest.String(), err)
			continue
		}
		_ = blobPath

		if idxErr := s.indexLayerFiles(ctx, digest.String()); idxErr != nil {
			s.logger.Warnf("failed to index layer files for %s: %v", digest.String(), idxErr)
		}
	}

	if err := s.cache.IndexImage(ctx, repo, tag, layers); err != nil {
		return err
	}

	if err := s.cache.InvalidateLayerStatsCache(ctx, repo, tag); err != nil {
		s.logger.Warnf("failed to invalidate layer stats cache for %s/%s: %v", repo, tag, err)
	}
	if err := s.cache.InvalidateLayersUsageCache(ctx, repo); err != nil {
		s.logger.Warnf("failed to invalidate layers usage cache for %s: %v", repo, err)
	}
	s.precomputeAndCacheLayerStats(ctx, client, repo, tag)

	return nil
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
