package fsview

import (
	"context"
	"fmt"
	"os"

	"oci-backend/internal/cache"
)

const maxFileSize = 1024 * 1024

type FSView struct {
	cache           *cache.Cache
	cumulativeCache *CumulativeCache
}

func NewFSView(c *cache.Cache) *FSView {
	return &FSView{
		cache:           c,
		cumulativeCache: NewCumulativeCache(),
	}
}

func (f *FSView) GetOrBuildCumulative(ctx context.Context, manifestDigest string, layers []cache.ManifestLayer, layerIndex int) ([]FileInfo, error) {
	if cached, ok := f.cumulativeCache.Get(manifestDigest, layerIndex); ok {
		return cached, nil
	}

	baseFiles, nearestIdx, found := f.cumulativeCache.GetNearest(manifestDigest, layerIndex)
	if !found {
		nearestIdx = 0
		baseFiles = nil
	}

	files := make([]FileInfo, 0, len(baseFiles))
	files = append(files, baseFiles...)

	for i := nearestIdx; i < layerIndex && i < len(layers); i++ {
		layerFiles, err := f.GetLayerFiles(ctx, layers[i])
		if err != nil {
			return nil, fmt.Errorf("failed to get files from layer %d: %w", i+1, err)
		}
		files = append(files, layerFiles...)
		files = MergeFiles(files)

		f.cumulativeCache.Set(manifestDigest, i+1, files)
	}

	return files, nil
}

func (f *FSView) GetLayerFiles(ctx context.Context, layer cache.ManifestLayer) ([]FileInfo, error) {
	entries, err := f.cache.SQLite().GetFilesByLayer(ctx, layer.LayerDigest)
	if err == nil && len(entries) > 0 {
		return convertFileEntries(entries), nil
	}
	blobPath := f.cache.GetLayerBlobPath(layer.LayerDigest)
	return ExtractFilesFromFile(blobPath)
}

func convertFileEntries(entries []cache.FileEntry) []FileInfo {
	files := make([]FileInfo, len(entries))
	for i, e := range entries {
		files[i] = FileInfo{
			Path:     e.Path,
			Type:     e.FileType,
			Size:     e.Size,
			Mode:     e.Mode,
			Name:     getBaseName(e.Path),
			Linkname: e.Linkname,
			Uid:      e.Uid,
			Gid:      e.Gid,
		}
	}
	return files
}

func (f *FSView) getNonEmptyLayers(ctx context.Context, manifestDigest string) ([]cache.ManifestLayer, error) {
	allLayers, err := f.cache.GetManifestLayers(ctx, manifestDigest)
	if err != nil {
		return nil, fmt.Errorf("failed to get layers: %w", err)
	}

	var layers []cache.ManifestLayer
	for _, l := range allLayers {
		if l.LayerDigest != "" {
			layers = append(layers, l)
		}
	}

	if len(layers) == 0 {
		return nil, fmt.Errorf("no layers found for manifest %s", manifestDigest)
	}

	return layers, nil
}

func (f *FSView) buildCumulativeFS(ctx context.Context, manifestDigest string, layers []cache.ManifestLayer, layerIndex int) ([]FileInfo, []*TreeNode, error) {
	files, err := f.GetOrBuildCumulative(ctx, manifestDigest, layers, layerIndex)
	if err != nil {
		return nil, nil, err
	}

	nodes := BuildFileTree(files)

	if layerIndex >= 1 {
		prevFiles, err := f.GetOrBuildCumulative(ctx, manifestDigest, layers, layerIndex-1)
		if err != nil {
			return nil, nil, err
		}

		diff := ComputeDiff(prevFiles, files)
		ApplyChangeType(nodes, diff)
	}

	return files, nodes, nil
}

func applyFSTreeFilters(nodes []*TreeNode, filter string, fileType string, mode string, changeTypeFilter string) []*TreeNode {
	if filter != "" || fileType != "" {
		nodes = FilterNodes(nodes, filter, fileType)
	}

	if changeTypeFilter != "" && changeTypeFilter != "all" {
		nodes = FilterNodesByChangeType(nodes, changeTypeFilter)
	} else if mode == "diff" {
		nodes = FilterNodesByChangeType(nodes, "added,modified,removed")
	}

	return nodes
}

func computeFSTotals(files []FileInfo) (int, int, int64) {
	totalFiles := 0
	totalDirs := 0
	var totalSize int64
	for _, file := range files {
		if file.Type == FileTypeDirectory {
			totalDirs++
		} else {
			totalFiles++
		}
		totalSize += file.Size
	}
	return totalFiles, totalDirs, totalSize
}

func (f *FSView) GetFilesystem(ctx context.Context, manifestDigest string, layerIndex int, filter string, fileType string, page, pageSize int, mode string, changeTypeFilter string) (*FSResult, error) {
	layers, err := f.getNonEmptyLayers(ctx, manifestDigest)
	if err != nil {
		return nil, err
	}

	if layerIndex < 1 || layerIndex > len(layers) {
		layerIndex = len(layers)
	}

	currentLayer := layers[layerIndex-1]

	files, nodes, err := f.buildCumulativeFS(ctx, manifestDigest, layers, layerIndex)
	if err != nil {
		return nil, err
	}

	nodes = applyFSTreeFilters(nodes, filter, fileType, mode, changeTypeFilter)
	totalFiles, totalDirs, totalSize := computeFSTotals(files)

	return &FSResult{
		LayerIndex:       layerIndex,
		LayerDigest:      currentLayer.LayerDigest,
		TotalFiles:       totalFiles,
		TotalDirectories: totalDirs,
		TotalSize:        totalSize,
		Nodes:            nodes,
	}, nil
}

func (f *FSView) GetFileContent(ctx context.Context, repo, tag, filePath string, layerIndex int) (*FileContentResult, error) {
	manifestDigest, err := f.cache.GetManifestDigest(ctx, repo, tag)
	if err != nil || manifestDigest == "" {
		return nil, fmt.Errorf("no manifest digest found for %s:%s", repo, tag)
	}

	layers, err := f.cache.GetManifestLayers(ctx, manifestDigest)
	if err != nil {
		return nil, fmt.Errorf("failed to get layers: %w", err)
	}

	if len(layers) == 0 {
		return nil, fmt.Errorf("no layers found")
	}

	if layerIndex < 1 || layerIndex > len(layers) {
		layerIndex = len(layers)
	}

	for i := layerIndex - 1; i >= 0; i-- {
		layer := layers[i]

		entry, sqlErr := f.cache.SQLite().GetFileByPath(ctx, layer.LayerDigest, filePath)
		if sqlErr == nil && entry != nil {
			blobPath := f.cache.GetLayerBlobPath(layer.LayerDigest)
			data, readErr := ReadFileFromTar(blobPath, filePath)
			if readErr == nil {
				fileSize := int64(len(data))
				contentType := "binary"
				truncated := false
				if fileSize > maxFileSize {
					data = data[:maxFileSize]
					truncated = true
				}
				if IsTextFile(filePath, data) {
					contentType = "text"
				}
				return &FileContentResult{
					Path:        filePath,
					Size:        entry.Size,
					ContentType: contentType,
					Data:        data,
					Truncated:   truncated,
				}, nil
			}
		}

		layerFiles, lErr := f.GetLayerFiles(ctx, layer)
		if lErr != nil {
			continue
		}

		for _, file := range layerFiles {
			if file.Path == filePath {
				blobPath := f.cache.GetLayerBlobPath(layer.LayerDigest)
				data, readErr := ReadFileFromTar(blobPath, filePath)
				if readErr != nil {
					continue
				}
				fileSize := int64(len(data))
				contentType := "binary"
				truncated := false
				if fileSize > maxFileSize {
					data = data[:maxFileSize]
					truncated = true
				}
				if IsTextFile(filePath, data) {
					contentType = "text"
				}
				return &FileContentResult{
					Path:        filePath,
					Size:        file.Size,
					ContentType: contentType,
					Data:        data,
					Truncated:   truncated,
				}, nil
			}
		}
	}

	return nil, fmt.Errorf("file not found: %s", filePath)
}

func (f *FSView) DownloadFile(ctx context.Context, repo, tag, filePath string, layerIndex int) ([]byte, int64, error) {
	manifestDigest, err := f.cache.GetManifestDigest(ctx, repo, tag)
	if err != nil || manifestDigest == "" {
		return nil, 0, fmt.Errorf("no manifest digest found for %s:%s", repo, tag)
	}

	layers, err := f.cache.GetManifestLayers(ctx, manifestDigest)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get layers: %w", err)
	}

	if len(layers) == 0 {
		return nil, 0, fmt.Errorf("no layers found")
	}

	if layerIndex < 1 || layerIndex > len(layers) {
		layerIndex = len(layers)
	}

	for i := layerIndex - 1; i >= 0; i-- {
		layer := layers[i]

		entry, sqlErr := f.cache.SQLite().GetFileByPath(ctx, layer.LayerDigest, filePath)
		if sqlErr == nil && entry != nil {
			blobPath := f.cache.GetLayerBlobPath(layer.LayerDigest)
			data, readErr := ReadFileFromTar(blobPath, filePath)
			if readErr == nil {
				return data, entry.Size, nil
			}
		}

		layerFiles, lErr := f.GetLayerFiles(ctx, layer)
		if lErr != nil {
			continue
		}

		for _, file := range layerFiles {
			if file.Path == filePath {
				blobPath := f.cache.GetLayerBlobPath(layer.LayerDigest)
				data, readErr := ReadFileFromTar(blobPath, filePath)
				if readErr != nil {
					continue
				}
				return data, file.Size, nil
			}
		}
	}

	return nil, 0, fmt.Errorf("file not found: %s", filePath)
}

func (f *FSView) GetLayerStats(ctx context.Context, repo, tag string) ([]LayerStat, int64, error) {
	manifestDigest, err := f.cache.GetManifestDigest(ctx, repo, tag)
	if err != nil || manifestDigest == "" {
		return nil, 0, fmt.Errorf("no manifest digest found for %s:%s", repo, tag)
	}

	layers, err := f.cache.GetManifestLayers(ctx, manifestDigest)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get layers: %w", err)
	}

	var stats []LayerStat
	var totalSize int64

	for i, layer := range layers {
		blobPath := f.cache.GetLayerBlobPath(layer.LayerDigest)
		info, err := os.Stat(blobPath)
		if err != nil {
			continue
		}

		size := info.Size()
		totalSize += size

		percent := 0.0
		if totalSize > 0 {
			percent = float64(size) * 100 / float64(totalSize)
		}

		stats = append(stats, LayerStat{
			Index:   i + 1,
			Size:    size,
			Percent: percent,
		})
	}

	return stats, totalSize, nil
}

type LayerStat struct {
	Index   int     `json:"index"`
	Size    int64   `json:"size"`
	Percent float64 `json:"percent"`
}
