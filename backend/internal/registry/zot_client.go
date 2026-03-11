package registry

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/v1/remote"
)

type ZotClient struct {
	registryURL string
	username    string
	password    string
}

func NewZotClient(url, username, password string) *ZotClient {
	return &ZotClient{
		registryURL: url,
		username:    username,
		password:    password,
	}
}

func (c *ZotClient) getAuth() authn.Authenticator {
	return authn.FromConfig(authn.AuthConfig{
		Username: c.username,
		Password: c.password,
	})
}

func (c *ZotClient) ListRepositories(ctx context.Context, page, pageSize int) (*TreeResponse, error) {
	registry, err := name.NewRegistry(c.registryURL)
	if err != nil {
		return nil, fmt.Errorf("failed to create registry: %w", err)
	}

	catalog, err := remote.Catalog(ctx, registry, remote.WithAuth(c.getAuth()))
	if err != nil {
		return nil, fmt.Errorf("failed to list repositories: %w", err)
	}

	repos := catalog

	sort.Strings(repos)

	groupedRepos := c.groupRepositories(repos)

	allNodes := make([]RepositoryNode, 0, len(groupedRepos))

	for _, group := range groupedRepos {
		size, _ := c.calculateGroupSize(ctx, group.repos)

		allNodes = append(allNodes, RepositoryNode{
			Name:      group.name,
			Type:      group.groupType,
			Path:      group.path,
			Level:     0,
			RepoCount: group.repoCount,
			Size:      size,
			SizeHuman: formatBytes(size),
		})
	}

	for i := range allNodes {
		if allNodes[i].Type == "repository" {
			tags, err := c.GetRepositoryTags(ctx, allNodes[i].Path)
			if err == nil && len(tags) > 0 {
				if len(tags) > 5 {
					tags = tags[:5]
				}
				allNodes[i].Tags = tags
			}

			repoSize, err := c.GetRepositorySize(ctx, allNodes[i].Path)
			if err == nil {
				allNodes[i].Size = repoSize
				allNodes[i].SizeHuman = formatBytes(repoSize)
			}
		}
	}

	sort.Slice(allNodes, func(i, j int) bool {
		return strings.ToLower(allNodes[i].Name) < strings.ToLower(allNodes[j].Name)
	})

	totalCount := len(allNodes)
	start := (page - 1) * pageSize
	if start >= totalCount {
		return &TreeResponse{
			Nodes:      []RepositoryNode{},
			TotalCount: totalCount,
			Page:       page,
			PageSize:   pageSize,
			HasNext:    false,
		}, nil
	}

	end := start + pageSize
	if end > totalCount {
		end = totalCount
	}

	hasNext := end < totalCount

	return &TreeResponse{
		Nodes:      allNodes[start:end],
		TotalCount: totalCount,
		Page:       page,
		PageSize:   pageSize,
		HasNext:    hasNext,
	}, nil
}

type repoGroup struct {
	name      string
	path      string
	groupType string
	repos     []string
	repoCount int
}

func (c *ZotClient) groupRepositories(repos []string) []repoGroup {
	groups := make(map[string]*repoGroup)
	var groupNames []string

	for _, repo := range repos {
		parts := strings.SplitN(repo, "/", 2)
		if len(parts) == 1 {
			if _, ok := groups[repo]; !ok {
				groups[repo] = &repoGroup{
					name:      repo,
					path:      repo,
					groupType: "repository",
					repos:     []string{repo},
					repoCount: 1,
				}
				groupNames = append(groupNames, repo)
			}
		} else {
			dir := parts[0]
			if _, ok := groups[dir]; !ok {
				groups[dir] = &repoGroup{
					name:      dir,
					path:      dir,
					groupType: "directory",
					repos:     []string{},
					repoCount: 0,
				}
				groupNames = append(groupNames, dir)
			}
			groups[dir].repos = append(groups[dir].repos, repo)
			groups[dir].repoCount++
		}
	}

	result := make([]repoGroup, 0, len(groups))
	for _, name := range groupNames {
		result = append(result, *groups[name])
	}

	return result
}

func (c *ZotClient) calculateGroupSize(ctx context.Context, repos []string) (int64, error) {
	var totalSize int64
	for _, repo := range repos {
		size, err := c.GetRepositorySize(ctx, repo)
		if err != nil {
			continue
		}
		totalSize += size
	}
	return totalSize, nil
}

func (c *ZotClient) GetRepositoryTags(ctx context.Context, repoPath string) ([]string, error) {
	repo, err := name.NewRepository(fmt.Sprintf("%s/%s", c.registryURL, repoPath))
	if err != nil {
		return nil, fmt.Errorf("failed to create repository: %w", err)
	}

	tags, err := remote.List(repo, remote.WithAuth(c.getAuth()), remote.WithContext(ctx))
	if err != nil {
		return nil, fmt.Errorf("failed to list tags: %w", err)
	}

	sort.Strings(tags)
	return tags, nil
}

func (c *ZotClient) GetRepositorySize(ctx context.Context, repoPath string) (int64, error) {
	repo, err := name.NewRepository(fmt.Sprintf("%s/%s", c.registryURL, repoPath))
	if err != nil {
		return 0, fmt.Errorf("failed to create repository: %w", err)
	}

	tags, err := remote.List(repo, remote.WithAuth(c.getAuth()), remote.WithContext(ctx))
	if err != nil {
		return 0, fmt.Errorf("failed to list tags: %w", err)
	}

	var totalSize int64
	for _, tag := range tags {
		tagRef, err := name.NewTag(fmt.Sprintf("%s/%s:%s", c.registryURL, repoPath, tag))
		if err != nil {
			continue
		}

		img, err := remote.Image(tagRef, remote.WithAuth(c.getAuth()), remote.WithContext(ctx))
		if err != nil {
			continue
		}

		manifest, err := img.Manifest()
		if err != nil {
			continue
		}

		for _, layer := range manifest.Layers {
			totalSize += layer.Size
		}
	}

	return totalSize, nil
}

func (c *ZotClient) GetChildren(ctx context.Context, parentPath string, page, pageSize int) (*TreeResponse, error) {
	registry, err := name.NewRegistry(c.registryURL)
	if err != nil {
		return nil, fmt.Errorf("failed to create registry: %w", err)
	}

	catalog, err := remote.Catalog(ctx, registry, remote.WithAuth(c.getAuth()))
	if err != nil {
		return nil, fmt.Errorf("failed to list repositories: %w", err)
	}

	prefix := parentPath + "/"
	children := c.filterChildren(catalog, prefix)

	sort.Strings(children)

	childGroups := c.groupRepositoriesWithPrefix(children, parentPath)

	level := strings.Count(parentPath, "/") + 1

	allNodes := make([]RepositoryNode, 0, len(childGroups))

	for _, group := range childGroups {
		size, _ := c.calculateGroupSize(ctx, group.repos)

		allNodes = append(allNodes, RepositoryNode{
			Name:      group.name,
			Type:      group.groupType,
			Path:      group.path,
			Level:     level,
			RepoCount: group.repoCount,
			Size:      size,
			SizeHuman: formatBytes(size),
		})
	}

	for i := range allNodes {
		if allNodes[i].Type == "repository" {
			tags, err := c.GetRepositoryTags(ctx, allNodes[i].Path)
			if err == nil && len(tags) > 0 {
				if len(tags) > 5 {
					tags = tags[:5]
				}
				allNodes[i].Tags = tags
			}

			repoSize, err := c.GetRepositorySize(ctx, allNodes[i].Path)
			if err == nil {
				allNodes[i].Size = repoSize
				allNodes[i].SizeHuman = formatBytes(repoSize)
			}
		}
	}

	sort.Slice(allNodes, func(i, j int) bool {
		return strings.ToLower(allNodes[i].Name) < strings.ToLower(allNodes[j].Name)
	})

	totalCount := len(allNodes)
	start := (page - 1) * pageSize
	if start >= totalCount {
		return &TreeResponse{
			Nodes:      []RepositoryNode{},
			TotalCount: totalCount,
			Page:       page,
			PageSize:   pageSize,
			HasNext:    false,
		}, nil
	}

	end := start + pageSize
	if end > totalCount {
		end = totalCount
	}

	hasNext := end < totalCount

	return &TreeResponse{
		Nodes:      allNodes[start:end],
		TotalCount: totalCount,
		Page:       page,
		PageSize:   pageSize,
		HasNext:    hasNext,
	}, nil
}

func (c *ZotClient) filterChildren(repos []string, prefix string) []string {
	var result []string
	for _, repo := range repos {
		if strings.HasPrefix(repo, prefix) {
			remainder := strings.TrimPrefix(repo, prefix)
			if !strings.Contains(remainder, "/") {
				result = append(result, remainder)
			} else {
				firstComponent := strings.SplitN(remainder, "/", 2)[0]
				if !contains(result, firstComponent) {
					result = append(result, firstComponent)
				}
			}
		}
	}
	return result
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func (c *ZotClient) groupRepositoriesWithPrefix(repos []string, parentPath string) []repoGroup {
	groups := make(map[string]*repoGroup)
	var groupNames []string

	for _, repo := range repos {
		parts := strings.SplitN(repo, "/", 2)
		fullPath := parentPath + "/" + repo
		if len(parts) == 1 {
			if _, ok := groups[repo]; !ok {
				groups[repo] = &repoGroup{
					name:      repo,
					path:      fullPath,
					groupType: "repository",
					repos:     []string{fullPath},
					repoCount: 1,
				}
				groupNames = append(groupNames, repo)
			}
		} else {
			dir := parts[0]
			if _, ok := groups[dir]; !ok {
				groups[dir] = &repoGroup{
					name:      dir,
					path:      parentPath + "/" + dir,
					groupType: "directory",
					repos:     []string{},
					repoCount: 0,
				}
				groupNames = append(groupNames, dir)
			}
			groups[dir].repos = append(groups[dir].repos, fullPath)
			groups[dir].repoCount++
		}
	}

	result := make([]repoGroup, 0, len(groups))
	for _, name := range groupNames {
		result = append(result, *groups[name])
	}

	return result
}

func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
