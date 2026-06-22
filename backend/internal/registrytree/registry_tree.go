package registrytree

import (
	"context"
	"fmt"
	"path"
	"sort"
	"strings"

	"oci-backend/internal/logger"
	"oci-backend/internal/registry"
	"oci-backend/internal/tree"
)

type RegistryTree struct {
	client registry.RegistryClient
	logger *logger.Logger
}

func New(client registry.RegistryClient, logger *logger.Logger) tree.TreeTraverser {
	return &RegistryTree{
		client: client,
		logger: logger,
	}
}

func (rt *RegistryTree) GetTree(ctx context.Context, client registry.RegistryClient, treePath string, params tree.TreeParams) (*tree.TreeResult, error) {
	rt.logger.WithContext(ctx).Infof("Getting tree for path: %s", treePath)

	if params.PageSize == 0 {
		params.PageSize = 20
	}
	if params.Page < 1 {
		params.Page = 1
	}

	repos, err := client.ListRepositories(ctx)
	if err != nil {
		return nil, err
	}

	filteredRepos := filterReposByPath(repos, treePath)

	directories := extractDirectories(filteredRepos, treePath, client, ctx)
	repositoryNodes := extractRepositories(filteredRepos, treePath, client, ctx)

	allNodes := make([]tree.Node, 0, len(directories)+len(repositoryNodes))
	allNodes = append(allNodes, directories...)
	allNodes = append(allNodes, repositoryNodes...)

	if params.Search != "" {
		searchLower := strings.ToLower(params.Search)
		var filtered []tree.Node
		for _, n := range allNodes {
			if strings.Contains(strings.ToLower(n.Name), searchLower) {
				filtered = append(filtered, n)
			}
		}
		allNodes = filtered
	}

	sort.Slice(allNodes, func(i, j int) bool {
		if allNodes[i].Type != allNodes[j].Type {
			return allNodes[i].Type == tree.NodeTypeDirectory
		}
		return allNodes[i].Name < allNodes[j].Name
	})

	level := 0
	if treePath != "" {
		level = strings.Count(treePath, "/") + 1
	}
	for i := range allNodes {
		allNodes[i].Level = level
	}

	totalCount := len(allNodes)
	start := (params.Page - 1) * params.PageSize
	end := start + params.PageSize
	if start > totalCount {
		start = totalCount
	}
	if end > totalCount {
		end = totalCount
	}

	pagedNodes := allNodes[start:end]

	return &tree.TreeResult{
		Nodes:      pagedNodes,
		TotalCount: totalCount,
		Page:       params.Page,
		PageSize:   params.PageSize,
		HasNext:    end < totalCount,
	}, nil
}

func filterReposByPath(repos []string, treePath string) []string {
	if treePath == "" {
		return repos
	}

	var filtered []string
	prefix := treePath + "/"

	for _, repo := range repos {
		if strings.HasPrefix(repo, prefix) {
			filtered = append(filtered, repo)
		}
	}

	return filtered
}

func extractDirectories(repos []string, treePath string, client registry.RegistryClient, ctx context.Context) []tree.Node {
	dirMap := make(map[string]bool)

	for _, repo := range repos {
		relPath := strings.TrimPrefix(repo, treePath)
		if relPath == "" {
			continue
		}
		relPath = strings.TrimPrefix(relPath, "/")
		parts := strings.Split(relPath, "/")
		if len(parts) > 1 {
			dirMap[parts[0]] = true
		}
	}

	dirs := make([]tree.Node, 0, len(dirMap))
	for name := range dirMap {
		fullPath := path.Join(treePath, name)
		dirSize := calculateDirSize(repos, fullPath, client, ctx)
		dirs = append(dirs, tree.Node{
			Name:      name,
			Type:      tree.NodeTypeDirectory,
			Path:      fullPath,
			RepoCount: countReposInDir(repos, fullPath),
			Size:      dirSize,
			SizeHuman: formatSize(dirSize),
		})
	}

	return dirs
}

func calculateDirSize(repos []string, dirPath string, client registry.RegistryClient, ctx context.Context) int64 {
	prefix := dirPath + "/"
	var totalSize int64
	layerSeen := make(map[string]bool)
	subDirs := make(map[string]bool)

	for _, repo := range repos {
		if !strings.HasPrefix(repo, prefix) {
			continue
		}

		relPath := strings.TrimPrefix(repo, dirPath)
		relPath = strings.TrimPrefix(relPath, "/")

		slashIdx := strings.Index(relPath, "/")
		if slashIdx >= 0 {
			subDir := relPath[:slashIdx]
			if !subDirs[subDir] {
				subDirs[subDir] = true
			}
			continue
		}

		tags, err := client.GetTags(ctx, repo)
		if err != nil || len(tags) == 0 {
			continue
		}

		for _, tag := range tags {
			manifestInfo, err := client.GetManifestDigest(ctx, repo, tag, "")
			if err != nil {
				continue
			}

			imageInfo, _, err := client.GetLayersByManifestDigest(ctx, repo, tag, "", false)
			if err != nil {
				if !layerSeen[manifestInfo.Digest] {
					layerSeen[manifestInfo.Digest] = true
					totalSize += manifestInfo.Size
				}
				continue
			}
			for _, layer := range imageInfo.Layers {
				if layer.Digest != "" && !layerSeen[layer.Digest] {
					layerSeen[layer.Digest] = true
					totalSize += layer.Size
				}
			}
		}
	}

	for sub := range subDirs {
		totalSize += calculateDirSize(repos, prefix+sub, client, ctx)
	}

	return totalSize
}

func countReposInDir(repos []string, dirPath string) int64 {
	prefix := dirPath + "/"
	count := 0
	for _, repo := range repos {
		if strings.HasPrefix(repo, prefix) {
			count++
		}
	}
	return int64(count)
}

func extractRepositories(repos []string, treePath string, client registry.RegistryClient, ctx context.Context) []tree.Node {
	var result []tree.Node
	prefix := treePath + "/"

	for _, repo := range repos {
		relPath := strings.TrimPrefix(repo, treePath)
		relPath = strings.TrimPrefix(relPath, "/")

		if strings.Contains(relPath, "/") {
			continue
		}

		if treePath != "" && !strings.HasPrefix(repo, prefix) {
			continue
		}

		tags, err := client.GetTags(ctx, repo)
		if err != nil || len(tags) == 0 {
			continue
		}

		sort.Strings(tags)
		if len(tags) > 5 {
			tags = tags[:5]
		}

		tagInfos := make([]tree.TagInfo, 0, len(tags))
		var totalSize int64
		var totalLayerSize int64
		var totalLayers int
		layerSeen := make(map[string]bool)
		for _, tag := range tags {
			manifestInfo, err := client.GetManifestDigest(ctx, repo, tag, "")
			if err != nil {
				continue
			}
			tagInfos = append(tagInfos, tree.TagInfo{
				Name:   tag,
				Digest: manifestInfo.Digest,
			})

			imageInfo, _, err := client.GetLayersByManifestDigest(ctx, repo, tag, "", false)
			if err != nil {
				totalSize += manifestInfo.Size
				continue
			}
			for _, layer := range imageInfo.Layers {
				if layer.Digest != "" {
					totalLayers++
					totalLayerSize += layer.Size
					if !layerSeen[layer.Digest] {
						layerSeen[layer.Digest] = true
						totalSize += layer.Size
					}
				}
			}
		}

		if len(tagInfos) == 0 {
			continue
		}

		var reuseCoefficient *float64
		var storageSavingsBytes *int64
		if totalLayers > 0 {
			uniqueCount := len(layerSeen)
			rc := 1.0 - float64(uniqueCount)/float64(totalLayers)
			reuseCoefficient = &rc
			ss := totalLayerSize - totalSize
			storageSavingsBytes = &ss
		}

		result = append(result, tree.Node{
			Name:                path.Base(repo),
			Type:                tree.NodeTypeRepository,
			Path:                repo,
			Tags:                tagInfos,
			Size:                totalSize,
			SizeHuman:           formatSize(totalSize),
			ReuseCoefficient:    reuseCoefficient,
			StorageSavingsBytes: storageSavingsBytes,
		})
	}

	return result
}

func formatSize(size int64) string {
	const unit = 1024
	if size < unit {
		return "< 1 KB"
	}
	if size < unit*unit {
		return fmt.Sprintf("%.1f KB", float64(size)/float64(unit))
	}
	if size < unit*unit*unit {
		return fmt.Sprintf("%.1f MB", float64(size)/float64(unit*unit))
	}
	return fmt.Sprintf("%.1f GB", float64(size)/float64(unit*unit*unit))
}
