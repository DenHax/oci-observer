package registry

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/name"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"github.com/sirupsen/logrus"
)

var (
	ErrArtifactNotFound    = errors.New("artifact not found")
	ErrRegistryUnavailable = errors.New("registry unavailable")
	ErrInvalidCredentials  = errors.New("invalid credentials")
)

type LayerInfo struct {
	Digest  string `json:"digest"`
	Size    int64  `json:"size"`
	Command string `json:"command,omitempty"`
}

type ImageInfo struct {
	Architecture string       `json:"architecture"`
	OS           string       `json:"os"`
	OSVersion    string       `json:"os_version,omitempty"`
	Layers       []LayerInfo  `json:"layers"`
	TotalSize    int64        `json:"total_size"`
	Config       *ImageConfig `json:"config,omitempty"`
}

type ImageConfig struct {
	Cmd          []string            `json:"cmd,omitempty"`
	Entrypoint   []string            `json:"entrypoint,omitempty"`
	Env          []string            `json:"env,omitempty"`
	Volumes      map[string]struct{} `json:"volumes,omitempty"`
	WorkingDir   string              `json:"working_dir,omitempty"`
	User         string              `json:"user,omitempty"`
	ExposedPorts map[string]struct{} `json:"exposed_ports,omitempty"`
}

type ManifestInfo struct {
	Digest       string `json:"digest"`
	Size         int64  `json:"size"`
	MediaType    string `json:"media_type"`
	Architecture string `json:"architecture"`
	OS           string `json:"os"`
	OSVersion    string `json:"os_version,omitempty"`
	LayerCount   int    `json:"layer_count"`
}

type Credentials struct {
	Username string
	Password string
}

type RegistryClient interface {
	ListRepositories(ctx context.Context) ([]string, error)
	GetTags(ctx context.Context, repo string) ([]string, error)
	GetManifestSize(ctx context.Context, repo, tag string) (int64, error)
	GetImageLayers(ctx context.Context, repo, tag, platform string) (*ImageInfo, error)
	GetManifestDigest(ctx context.Context, repo, tag, platform string) (*ManifestInfo, error)
	GetLayersByManifestDigest(ctx context.Context, repo, tag, platform string, includeEmptyLayers bool) (*ImageInfo, *ManifestInfo, error)
	GetLayersByDigest(ctx context.Context, registry, repo, digest string, includeEmptyLayers bool) (*ImageInfo, *ManifestInfo, error)
	GetRegistry() string
	GetCredentials() Credentials
}

type registryClient struct {
	registry string
	auth     authn.Authenticator
	logger   *logrus.Logger
	creds    Credentials
}

func NewRegistryClient(registryURL string, creds Credentials, logger *logrus.Logger) (RegistryClient, error) {
	auth := authn.FromConfig(authn.AuthConfig{
		Username: creds.Username,
		Password: creds.Password,
	})

	// Strip the scheme (http:// or https://) from the registry URL
	// go-containerregistry expects just the authority (e.g., "zot:5000" or "localhost:5000")
	registry := strings.TrimPrefix(registryURL, "http://")
	registry = strings.TrimPrefix(registry, "https://")

	return &registryClient{
		registry: registry,
		auth:     auth,
		logger:   logger,
		creds:    creds,
	}, nil
}

func (c *registryClient) ListRepositories(ctx context.Context) ([]string, error) {
	c.logger.WithContext(ctx).Infof("Listing repositories from registry: %s", c.registry)

	reg, err := name.NewRegistry(c.registry)
	if err != nil {
		return nil, fmt.Errorf("failed to create registry reference: %w", err)
	}

	repos, err := remote.Catalog(ctx, reg, remote.WithAuth(c.auth))
	if err != nil {
		c.logger.WithContext(ctx).Errorf("Failed to list repositories: %v", err)

		if ctx.Err() == context.DeadlineExceeded {
			return nil, ErrRegistryUnavailable
		}

		errStr := err.Error()
		if strings.Contains(errStr, "UNAUTHORIZED") || strings.Contains(errStr, "401") {
			return nil, ErrInvalidCredentials
		}

		return nil, fmt.Errorf("failed to list repositories: %w", err)
	}

	c.logger.WithContext(ctx).Infof("Found %d repositories", len(repos))
	return repos, nil
}

func (c *registryClient) GetTags(ctx context.Context, repo string) ([]string, error) {
	c.logger.WithContext(ctx).Infof("Getting tags for repository: %s (registry: %s)", repo, c.registry)

	ref, err := name.NewRepository(c.registry + "/" + repo)
	if err != nil {
		return nil, fmt.Errorf("failed to create repository reference: %w", err)
	}

	tags, err := remote.List(ref, remote.WithAuth(c.auth))
	if err != nil {
		c.logger.WithContext(ctx).Errorf("Failed to list tags for %s: %v", repo, err)
		return nil, fmt.Errorf("failed to list tags: %w", err)
	}

	return tags, nil
}

func (c *registryClient) GetManifestSize(ctx context.Context, repo, tag string) (int64, error) {
	c.logger.WithContext(ctx).Debugf("Getting manifest size for %s:%s (registry: %s)", repo, tag, c.registry)

	ref, err := name.NewTag(c.registry + "/" + repo + ":" + tag)
	if err != nil {
		return 0, fmt.Errorf("failed to create tag reference: %w", err)
	}

	img, err := remote.Image(ref, remote.WithAuth(c.auth))
	if err != nil {
		return 0, fmt.Errorf("failed to get image: %w", err)
	}

	size, err := img.Size()
	if err != nil {
		return 0, fmt.Errorf("failed to get image size: %w", err)
	}

	return size, nil
}

func parsePlatform(platform string) v1.Platform {
	p := v1.Platform{}
	if platform == "" {
		return p
	}

	for _, part := range []string{platform} {
		switch {
		case part == "linux" || part == "windows" || part == "darwin":
			p.OS = part
		case part == "amd64" || part == "arm64" || part == "386" || part == "armv7":
			p.Architecture = part
		case part == "v8" || part == "v7":
			p.Variant = part
		}
	}

	if platform == "linux/amd64" {
		p.OS = "linux"
		p.Architecture = "amd64"
	} else if platform == "linux/arm64" {
		p.OS = "linux"
		p.Architecture = "arm64"
	} else if platform == "windows/amd64" {
		p.OS = "windows"
		p.Architecture = "amd64"
	}

	return p
}

func (c *registryClient) GetManifestDigest(ctx context.Context, repo, tag, platform string) (*ManifestInfo, error) {
	c.logger.WithContext(ctx).Infof("Getting manifest digest for %s:%s (platform: %s, registry: %s)", repo, tag, platform, c.registry)

	ref, err := name.NewTag(c.registry + "/" + repo + ":" + tag)
	if err != nil {
		return nil, fmt.Errorf("failed to create tag reference: %w", err)
	}

	opts := []remote.Option{remote.WithAuth(c.auth)}
	if platform != "" {
		opts = append(opts, remote.WithPlatform(parsePlatform(platform)))
	}

	img, err := remote.Image(ref, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to get image: %w", err)
	}

	digest, err := img.Digest()
	if err != nil {
		return nil, fmt.Errorf("failed to get digest: %w", err)
	}

	layers, err := img.Layers()
	if err != nil {
		return nil, fmt.Errorf("failed to get layers: %w", err)
	}

	configFile, err := img.ConfigFile()
	if err != nil {
		return nil, fmt.Errorf("failed to get config: %w", err)
	}

	totalSize := int64(0)
	for _, layer := range layers {
		layerSize, _ := layer.Size()
		totalSize += layerSize
	}

	m, err := img.Manifest()
	if err != nil {
		return nil, fmt.Errorf("failed to get manifest: %w", err)
	}

	manifest := &ManifestInfo{
		Digest:       digest.String(),
		Size:         totalSize,
		MediaType:    string(m.MediaType),
		Architecture: configFile.Architecture,
		OS:           configFile.OS,
		OSVersion:    configFile.OSVersion,
		LayerCount:   len(layers),
	}

	c.logger.WithContext(ctx).Infof("Found manifest digest for %s:%s: %s", repo, tag, manifest.Digest)
	return manifest, nil
}

func (c *registryClient) GetImageLayers(ctx context.Context, repo, tag, platform string) (*ImageInfo, error) {
	c.logger.WithContext(ctx).Infof("Getting layers for %s:%s (platform: %s, registry: %s)", repo, tag, platform, c.registry)

	ref, err := name.NewTag(c.registry + "/" + repo + ":" + tag)
	if err != nil {
		return nil, fmt.Errorf("failed to create tag reference: %w", err)
	}

	opts := []remote.Option{remote.WithAuth(c.auth)}
	if platform != "" {
		opts = append(opts, remote.WithPlatform(parsePlatform(platform)))
	}

	img, err := remote.Image(ref, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to get image: %w", err)
	}

	layers, err := img.Layers()
	if err != nil {
		return nil, fmt.Errorf("failed to get layers: %w", err)
	}

	configFile, err := img.ConfigFile()
	if err != nil {
		return nil, fmt.Errorf("failed to get config file: %w", err)
	}

	imageInfo := &ImageInfo{
		Architecture: configFile.Architecture,
		OS:           configFile.OS,
		OSVersion:    configFile.OSVersion,
		Layers:       make([]LayerInfo, 0, len(layers)),
		TotalSize:    0,
		Config: &ImageConfig{
			Cmd:          configFile.Config.Cmd,
			Entrypoint:   configFile.Config.Entrypoint,
			Env:          configFile.Config.Env,
			Volumes:      configFile.Config.Volumes,
			WorkingDir:   configFile.Config.WorkingDir,
			User:         configFile.Config.User,
			ExposedPorts: configFile.Config.ExposedPorts,
		},
	}

	for i, layer := range layers {
		digest, _ := layer.Digest()
		size, _ := layer.Size()

		command := ""
		if configFile.History != nil && i < len(configFile.History) {
			command = configFile.History[i].CreatedBy
		}

		layerInfo := LayerInfo{
			Digest:  digest.String(),
			Size:    size,
			Command: command,
		}

		imageInfo.Layers = append(imageInfo.Layers, layerInfo)
		imageInfo.TotalSize += size
	}

	c.logger.WithContext(ctx).Infof("Found %d layers for %s:%s", len(imageInfo.Layers), repo, tag)
	return imageInfo, nil
}

func (c *registryClient) GetLayersByManifestDigest(ctx context.Context, repo, tag, platform string, includeEmptyLayers bool) (*ImageInfo, *ManifestInfo, error) {
	c.logger.WithContext(ctx).Infof("Getting layers by manifest digest for %s:%s (platform: %s, includeEmptyLayers: %v, registry: %s)", repo, tag, platform, includeEmptyLayers, c.registry)

	ref, err := name.NewTag(c.registry + "/" + repo + ":" + tag)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create tag reference: %w", err)
	}

	opts := []remote.Option{remote.WithAuth(c.auth)}
	if platform != "" {
		opts = append(opts, remote.WithPlatform(parsePlatform(platform)))
	}

	img, err := remote.Image(ref, opts...)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get image: %w", err)
	}

	digest, err := img.Digest()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get digest: %w", err)
	}

	size, err := img.Size()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get size: %w", err)
	}

	layers, err := img.Layers()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get layers: %w", err)
	}

	configFile, err := img.ConfigFile()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get config: %w", err)
	}

	manifestMediaType, err := getManifestMediaType(img)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get manifest media type: %w", err)
	}

	manifestInfo := &ManifestInfo{
		Digest:       digest.String(),
		Size:         size,
		MediaType:    manifestMediaType,
		Architecture: configFile.Architecture,
		OS:           configFile.OS,
		OSVersion:    configFile.OSVersion,
		LayerCount:   len(layers),
	}

	imageInfo := &ImageInfo{
		Architecture: configFile.Architecture,
		OS:           configFile.OS,
		OSVersion:    configFile.OSVersion,
		Layers:       make([]LayerInfo, 0, len(layers)),
		TotalSize:    0,
		Config: &ImageConfig{
			Cmd:          configFile.Config.Cmd,
			Entrypoint:   configFile.Config.Entrypoint,
			Env:          configFile.Config.Env,
			Volumes:      configFile.Config.Volumes,
			WorkingDir:   configFile.Config.WorkingDir,
			User:         configFile.Config.User,
			ExposedPorts: configFile.Config.ExposedPorts,
		},
	}

	layerIndex := 0
	for _, h := range configFile.History {
		if h.EmptyLayer && !includeEmptyLayers {
			continue
		}

		command := h.CreatedBy

		var layerSize int64
		var layerDigest string
		if !h.EmptyLayer && layerIndex < len(layers) {
			layerSize, _ = layers[layerIndex].Size()
			digest, _ := layers[layerIndex].Digest()
			layerDigest = digest.String()
			layerIndex++
		}

		layerInfo := LayerInfo{
			Digest:  layerDigest,
			Size:    layerSize,
			Command: command,
		}

		imageInfo.Layers = append(imageInfo.Layers, layerInfo)
		imageInfo.TotalSize += layerSize
	}

	c.logger.WithContext(ctx).Infof("Found manifest %s with %d layers for %s:%s", manifestInfo.Digest, len(imageInfo.Layers), repo, tag)
	return imageInfo, manifestInfo, nil
}

func (c *registryClient) GetLayersByDigest(ctx context.Context, registry, repo, digest string, includeEmptyLayers bool) (*ImageInfo, *ManifestInfo, error) {
	c.logger.WithContext(ctx).Infof("Getting layers by digest: %s (includeEmptyLayers: %v, registry: %s, repo: %s)", digest, includeEmptyLayers, c.registry, repo)

	ref, err := name.NewDigest(c.registry + "/" + repo + "@" + digest)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create digest reference: %w", err)
	}

	img, err := remote.Image(ref, remote.WithAuth(c.auth))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get image by digest: %w", err)
	}

	manifestDigest, err := img.Digest()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get digest: %w", err)
	}

	size, err := img.Size()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get size: %w", err)
	}

	layers, err := img.Layers()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get layers: %w", err)
	}

	configFile, err := img.ConfigFile()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get config: %w", err)
	}

	manifestMediaType, err := getManifestMediaType(img)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get manifest media type: %w", err)
	}

	manifestInfo := &ManifestInfo{
		Digest:       manifestDigest.String(),
		Size:         size,
		MediaType:    manifestMediaType,
		Architecture: configFile.Architecture,
		OS:           configFile.OS,
		OSVersion:    configFile.OSVersion,
		LayerCount:   len(layers),
	}

	imageInfo := &ImageInfo{
		Architecture: configFile.Architecture,
		OS:           configFile.OS,
		OSVersion:    configFile.OSVersion,
		Layers:       make([]LayerInfo, 0, len(layers)),
		TotalSize:    0,
	}

	layerIndex := 0
	for _, h := range configFile.History {
		if h.EmptyLayer && !includeEmptyLayers {
			continue
		}

		command := h.CreatedBy

		var layerSize int64
		var layerDigest string
		if layerIndex < len(layers) {
			layerSize, _ = layers[layerIndex].Size()
			digest, _ := layers[layerIndex].Digest()
			layerDigest = digest.String()
			layerIndex++
		}

		layerInfo := LayerInfo{
			Digest:  layerDigest,
			Size:    layerSize,
			Command: command,
		}

		imageInfo.Layers = append(imageInfo.Layers, layerInfo)
		imageInfo.TotalSize += layerSize
	}

	c.logger.WithContext(ctx).Infof("Found manifest %s with %d layers", manifestInfo.Digest, len(imageInfo.Layers))
	return imageInfo, manifestInfo, nil
}

func (c *registryClient) GetRegistry() string {
	return c.registry
}

func (c *registryClient) GetCredentials() Credentials {
	return c.creds
}

func getManifestMediaType(img v1.Image) (string, error) {
	m, err := img.Manifest()
	if err != nil {
		return "", err
	}
	return string(m.MediaType), nil
}
