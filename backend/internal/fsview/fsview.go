package fsview

import (
	"context"
	"fmt"
	"os"

	"oci-backend/internal/cache"
)

const maxFileSize = 1024 * 1024

type FSView struct {
	cache *cache.Cache
}

func NewFSView(c *cache.Cache) *FSView {
	return &FSView{cache: c}
}

func (f *FSView) GetFilesystem(ctx context.Context, repo, tag string, layerIndex int, filter string, fileType string, page, pageSize int, mode string, changeTypeFilter string) (*FSResult, error) {
	image := cache.EscapeRepo(repo) + ":" + tag

	allLayers, err := f.cache.GetImageLayers(ctx, repo, tag)
	if err != nil {
		return nil, fmt.Errorf("failed to get layers: %w", err)
	}

	var layers []cache.ImageLayer
	for _, l := range allLayers {
		if l.LayerDigest != "" {
			layers = append(layers, l)
		}
	}

	if len(layers) == 0 {
		return nil, fmt.Errorf("no layers found for image %s", image)
	}

	if layerIndex < 1 || layerIndex > len(layers) {
		layerIndex = len(layers)
	}

	currentLayer := layers[layerIndex-1]

	var files []FileInfo
	var nodes []*TreeNode

	if mode == "full" {
		for i := 0; i < layerIndex; i++ {
			layer := layers[i]
			blobPath := f.cache.GetLayerBlobPath(layer.LayerDigest)
			layerFiles, err := ExtractFilesFromFile(blobPath)
			if err != nil {
				return nil, fmt.Errorf("failed to extract files from layer %d: %w", i+1, err)
			}
			files = append(files, layerFiles...)
		}
		files = MergeFiles(files)
		nodes = BuildFileTree(files)

		if layerIndex > 1 {
			var previousFiles []FileInfo
			for i := 0; i < layerIndex-1; i++ {
				layer := layers[i]
				blobPath := f.cache.GetLayerBlobPath(layer.LayerDigest)
				layerFiles, _ := ExtractFilesFromFile(blobPath)
				previousFiles = append(previousFiles, layerFiles...)
			}
			previousFiles = MergeFiles(previousFiles)
			diff := ComputeDiff(previousFiles, files)
			ApplyChangeType(nodes, diff)
		}
	} else {
		for i := 0; i < layerIndex; i++ {
			layer := layers[i]
			blobPath := f.cache.GetLayerBlobPath(layer.LayerDigest)
			layerFiles, err := ExtractFilesFromFile(blobPath)
			if err != nil {
				return nil, fmt.Errorf("failed to extract files from layer %d: %w", i+1, err)
			}
			files = append(files, layerFiles...)
		}
		files = MergeFiles(files)
		nodes = BuildFileTree(files)

		if layerIndex > 1 {
			var previousFiles []FileInfo
			for i := 0; i < layerIndex-1; i++ {
				layer := layers[i]
				blobPath := f.cache.GetLayerBlobPath(layer.LayerDigest)
				layerFiles, _ := ExtractFilesFromFile(blobPath)
				previousFiles = append(previousFiles, layerFiles...)
			}
			previousFiles = MergeFiles(previousFiles)
			diff := ComputeDiff(previousFiles, files)
			ApplyChangeType(nodes, diff)
		}
	}

	if filter != "" || fileType != "" {
		nodes = FilterNodes(nodes, filter, fileType)
	}

	if changeTypeFilter != "" && changeTypeFilter != "all" {
		nodes = FilterNodesByChangeType(nodes, changeTypeFilter)
	} else if mode == "diff" {
		nodes = FilterNodesByChangeType(nodes, "added,modified,removed")
	}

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
	layers, err := f.cache.GetImageLayers(ctx, repo, tag)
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
		blobPath := f.cache.GetLayerBlobPath(layer.LayerDigest)

		files, err := ExtractFilesFromFile(blobPath)
		if err != nil {
			continue
		}

		for _, file := range files {
			if file.Path == filePath {
				data, contentType, err := ReadFileContent(blobPath, maxFileSize)
				if err != nil {
					return nil, fmt.Errorf("failed to read file: %w", err)
				}

				result := &FileContentResult{
					Path:        filePath,
					Size:        file.Size,
					ContentType: contentType,
					Data:        data,
				}

				if file.Size > maxFileSize {
					result.Truncated = true
				}

				return result, nil
			}
		}
	}

	return nil, fmt.Errorf("file not found: %s", filePath)
}

func (f *FSView) DownloadFile(ctx context.Context, repo, tag, filePath string, layerIndex int) (string, int64, error) {
	layers, err := f.cache.GetImageLayers(ctx, repo, tag)
	if err != nil {
		return "", 0, fmt.Errorf("failed to get layers: %w", err)
	}

	if len(layers) == 0 {
		return "", 0, fmt.Errorf("no layers found")
	}

	if layerIndex < 1 || layerIndex > len(layers) {
		layerIndex = len(layers)
	}

	for i := layerIndex - 1; i >= 0; i-- {
		layer := layers[i]
		blobPath := f.cache.GetLayerBlobPath(layer.LayerDigest)

		files, err := ExtractFilesFromFile(blobPath)
		if err != nil {
			continue
		}

		for _, file := range files {
			if file.Path == filePath {
				return blobPath, file.Size, nil
			}
		}
	}

	return "", 0, fmt.Errorf("file not found: %s", filePath)
}

func (f *FSView) GetLayerStats(ctx context.Context, repo, tag string) ([]LayerStat, int64, error) {
	layers, err := f.cache.GetImageLayers(ctx, repo, tag)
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
