package fsview

type TreeNode struct {
	Name       string      `json:"name"`
	Path       string      `json:"path"`
	Type       string      `json:"type"`
	Size       int64       `json:"size"`
	Mode       int64       `json:"mode"`
	ModeString string      `json:"mode_string"`
	Uid        int         `json:"uid"`
	Gid        int         `json:"gid"`
	Linkname   string      `json:"linkname,omitempty"`
	Level      int         `json:"level"`
	ChangeType string      `json:"change_type,omitempty"`
	Children   []*TreeNode `json:"children,omitempty"`
}

type FSResult struct {
	LayerIndex       int         `json:"layer_index"`
	LayerDigest      string      `json:"layer_digest"`
	TotalFiles       int         `json:"total_files"`
	TotalDirectories int         `json:"total_directories"`
	TotalSize        int64       `json:"total_size"`
	Nodes            []*TreeNode `json:"nodes"`
}

type FileContentResult struct {
	Path        string `json:"path"`
	Size        int64  `json:"size"`
	ContentType string `json:"content_type"`
	Data        []byte `json:"data,omitempty"`
	Truncated   bool   `json:"truncated,omitempty"`
}

const (
	ChangeTypeAdded    = "added"
	ChangeTypeModified = "modified"
	ChangeTypeRemoved  = "removed"
)

const (
	FileTypeFile      = "file"
	FileTypeDirectory = "directory"
	FileTypeSymlink   = "symlink"
)

var textExtensions = map[string]bool{
	".conf":       true,
	".json":       true,
	".yaml":       true,
	".yml":        true,
	".xml":        true,
	".sh":         true,
	".bash":       true,
	".zsh":        true,
	".txt":        true,
	".md":         true,
	".ini":        true,
	".toml":       true,
	".env":        true,
	".properties": true,
	".log":        true,
	".lua":        true,
	".py":         true,
	".js":         true,
	".ts":         true,
	".go":         true,
	".rs":         true,
	".c":          true,
	".cpp":        true,
	".h":          true,
	".hpp":        true,
	".java":       true,
	".rb":         true,
	".php":        true,
	".pl":         true,
	".sql":        true,
	".html":       true,
	".css":        true,
	".scss":       true,
	".sass":       true,
	".less":       true,
}

var textMagicBytes = [][]byte{
	[]byte("<?xml"),
	[]byte("<!DOCTYPE"),
	[]byte("#!/"),
	[]byte("-----BEGIN"),
	[]byte("{"),
	[]byte("["),
}
