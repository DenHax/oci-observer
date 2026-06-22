package tree

import (
	"context"

	"oci-backend/internal/registry"
)

type NodeType string

const (
	NodeTypeDirectory  NodeType = "directory"
	NodeTypeRepository NodeType = "repository"
)

type Node struct {
	Name                string    `json:"name"`
	Type                NodeType  `json:"type"`
	Path                string    `json:"path"`
	Level               int       `json:"level"`
	RepoCount           int64     `json:"repo_count,omitempty"`
	Tags                []TagInfo `json:"tags,omitempty"`
	Size                int64     `json:"size"`
	SizeHuman           string    `json:"size_human"`
	ReuseCoefficient    *float64  `json:"reuse_coefficient,omitempty"`
	StorageSavingsBytes *int64    `json:"storage_savings_bytes,omitempty"`
}

type TagInfo struct {
	Name   string `json:"name"`
	Digest string `json:"digest"`
}

type TreeParams struct {
	Page     int
	PageSize int
	Search   string
}

type TreeResult struct {
	Nodes      []Node `json:"nodes"`
	TotalCount int    `json:"total_count"`
	Page       int    `json:"page"`
	PageSize   int    `json:"page_size"`
	HasNext    bool   `json:"has_next"`
}

type TreeTraverser interface {
	GetTree(ctx context.Context, client registry.RegistryClient, path string, params TreeParams) (*TreeResult, error)
}

type Layer struct {
	Index     int    `json:"index"`
	Digest    string `json:"digest"`
	Size      int64  `json:"size"`
	SizeHuman string `json:"size_human"`
	Command   string `json:"command,omitempty"`
}

type LayersResult struct {
	ManifestDigest string  `json:"manifest_digest"`
	Repository     string  `json:"repository,omitempty"`
	Tag            string  `json:"tag,omitempty"`
	Architecture   string  `json:"architecture,omitempty"`
	OS             string  `json:"os,omitempty"`
	OSVersion      string  `json:"os_version,omitempty"`
	Layers         []Layer `json:"layers"`
	TotalSize      int64   `json:"total_size"`
	TotalSizeHuman string  `json:"total_size_human"`
}

type ManifestResult struct {
	Repository   string `json:"repository"`
	Tag          string `json:"tag"`
	Digest       string `json:"digest"`
	Size         int64  `json:"size"`
	SizeHuman    string `json:"size_human"`
	Architecture string `json:"architecture,omitempty"`
	OS           string `json:"os,omitempty"`
	OSVersion    string `json:"os_version,omitempty"`
	LayerCount   int    `json:"layer_count"`
}

type LayersParams struct {
	Repo     string
	Tag      string
	Platform string
}

type LayersByDigestParams struct {
	Repo     string
	Digest   string
	Platform string
}

type ArtifactResult struct {
	Repository       string                 `json:"repository"`
	Tag              string                 `json:"tag"`
	Digest           string                 `json:"digest"`
	Size             int64                  `json:"size"`
	SizeHuman        string                 `json:"size_human"`
	Architecture     string                 `json:"architecture,omitempty"`
	OS               string                 `json:"os,omitempty"`
	OSVersion        string                 `json:"os_version,omitempty"`
	LayerCount       int                    `json:"layer_count"`
	Config           map[string]interface{} `json:"config,omitempty"`
	Annotations      map[string]string      `json:"annotations,omitempty"`
	Subject          string                 `json:"subject,omitempty"`
	Tags             []string               `json:"tags,omitempty"`
	LayerSizes       []int64                `json:"layer_sizes,omitempty"`
	TotalFileCount   int                    `json:"total_file_count,omitempty"`
	OverwrittenBytes int64                  `json:"overwritten_bytes,omitempty"`
	Layers           []ConfigLayer          `json:"layers,omitempty"`
	IndexingStatus   string                 `json:"indexing_status,omitempty"`
}

type ConfigLayer struct {
	Index     int    `json:"index"`
	Command   string `json:"command,omitempty"`
	Size      int64  `json:"size"`
	SizeHuman string `json:"size_human"`
	Digest    string `json:"digest"`
}

type FSResult struct {
	LayerIndex       int       `json:"layer_index"`
	LayerDigest      string    `json:"layer_digest"`
	TotalFiles       int       `json:"total_files"`
	TotalDirectories int       `json:"total_directories"`
	TotalSize        int64     `json:"total_size"`
	Nodes            []*FSNode `json:"nodes"`
}

type FSNode struct {
	Name       string    `json:"name"`
	Path       string    `json:"path"`
	Type       string    `json:"type"`
	Size       int64     `json:"size"`
	Mode       int64     `json:"mode,omitempty"`
	ModeString string    `json:"mode_string,omitempty"`
	Uid        int       `json:"uid"`
	Gid        int       `json:"gid"`
	Linkname   string    `json:"linkname,omitempty"`
	ChangeType string    `json:"change_type,omitempty"`
	Children   []*FSNode `json:"children,omitempty"`
}

type FileContentResult struct {
	Path        string `json:"path"`
	Size        int64  `json:"size"`
	ContentType string `json:"content_type"`
	Data        []byte `json:"data,omitempty"`
	Truncated   bool   `json:"truncated,omitempty"`
}

type LayersUsageResult struct {
	Repository          string           `json:"repository"`
	Tags                []string         `json:"tags"`
	Layers              []LayerUsageItem `json:"layers"`
	ReuseCoefficient    float64          `json:"reuse_coefficient"`
	StorageSavingsBytes int64            `json:"storage_savings_bytes"`
}

type LayerUsageItem struct {
	Index    int      `json:"index"`
	Digest   string   `json:"digest"`
	Size     int64    `json:"size"`
	Command  string   `json:"command,omitempty"`
	UsedBy   []string `json:"used_by"`
	Coverage float64  `json:"coverage"`
}

type TagsListItem struct {
	Name      string `json:"name"`
	Digest    string `json:"digest"`
	Size      int64  `json:"size"`
	SizeHuman string `json:"size_human"`
}

type TagsListResult struct {
	Repository string        `json:"repository"`
	Tags       []TagsListItem `json:"tags"`
}

type LayerStatsResult struct {
	Layers         []LayerStatItem `json:"layers"`
	TotalSize      int64           `json:"total_size"`
	TotalSizeHuman string          `json:"total_size_human"`
}

type LayerStatItem struct {
	Index            int             `json:"index"`
	Size             int64           `json:"size"`
	Digest           string          `json:"digest,omitempty"`
	Percent          float64         `json:"percent"`
	Command          string          `json:"command,omitempty"`
	FileStats        *LayerFileStats `json:"file_stats,omitempty"`
	FsStats          *LayerFileStats `json:"fs_stats,omitempty"`
	UnarchivedFsSize int64           `json:"unarchived_fs_size"`
	TopFiles         []FileSizeEntry `json:"top_files,omitempty"`
}

type FileSizeEntry struct {
	Rank      int    `json:"rank"`
	Path      string `json:"path"`
	Size      int64  `json:"size"`
	SizeHuman string `json:"size_human"`
}

type LayerFileStats struct {
	TotalFiles       int   `json:"total_files"`
	AddedFiles       int   `json:"added_files"`
	ModifiedFiles    int   `json:"modified_files"`
	RemovedFiles     int   `json:"removed_files"`
	WrittenBytes     int64 `json:"written_bytes"`
	OverwrittenBytes int64 `json:"overwritten_bytes"`
	DeletedBytes     int64 `json:"deleted_bytes"`
}
