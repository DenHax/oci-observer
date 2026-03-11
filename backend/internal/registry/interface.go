package registry

import (
	"context"
)

type RepositoryNode struct {
	Name      string   `json:"name"`
	Type      string   `json:"type"` // "directory" or "repository"
	Path      string   `json:"path"`
	Level     int      `json:"level"`                // nesting level (0 = root)
	RepoCount int      `json:"repo_count,omitempty"` // for directories
	Tags      []string `json:"tags,omitempty"`       // for repositories
	Size      int64    `json:"size"`                 // in bytes
	SizeHuman string   `json:"size_human"`           // human readable size
}

type TreeResponse struct {
	Nodes      []RepositoryNode `json:"nodes"`
	TotalCount int              `json:"total_count"`
	Page       int              `json:"page"`
	PageSize   int              `json:"page_size"`
	HasNext    bool             `json:"has_next"`
}

type Registry interface {
	ListRepositories(ctx context.Context, page, pageSize int) (*TreeResponse, error)
	GetChildren(ctx context.Context, parentPath string, page, pageSize int) (*TreeResponse, error)
	GetRepositoryTags(ctx context.Context, repoPath string) ([]string, error)
	GetRepositorySize(ctx context.Context, repoPath string) (int64, error)
}
