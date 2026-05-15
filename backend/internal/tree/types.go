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
	Name      string    `json:"name"`
	Type      NodeType  `json:"type"`
	Path      string    `json:"path"`
	Level     int       `json:"level"`
	RepoCount int64     `json:"repo_count,omitempty"`
	Tags      []TagInfo `json:"tags,omitempty"`
	Size      int64     `json:"size"`
	SizeHuman string    `json:"size_human"`
}

type TagInfo struct {
	Name   string `json:"name"`
	Digest string `json:"digest"`
}

type TreeParams struct {
	Page     int
	PageSize int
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
