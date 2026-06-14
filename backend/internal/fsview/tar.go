package fsview

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"sort"
)

type FileInfo struct {
	Name     string
	Path     string
	Type     string
	Size     int64
	Mode     int64
	Uid      int
	Gid      int
	Linkname string
}

func ExtractFilesFromTar(reader io.Reader) ([]FileInfo, error) {
	tr := tar.NewReader(reader)

	var files []FileInfo
	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read tar header: %w", err)
		}

		fileType := "file"
		switch header.Typeflag {
		case tar.TypeDir:
			fileType = "directory"
		case tar.TypeSymlink:
			fileType = "symlink"
		case tar.TypeLink:
			fileType = "hardlink"
		case tar.TypeChar, tar.TypeBlock:
			fileType = "device"
		}

		path := "/" + header.Name
		files = append(files, FileInfo{
			Name:     header.Name,
			Path:     normalizePath(path),
			Type:     fileType,
			Size:     header.Size,
			Mode:     int64(header.Mode),
			Uid:      header.Uid,
			Gid:      header.Gid,
			Linkname: header.Linkname,
		})
	}

	return files, nil
}

func ExtractFilesFromFile(filepath string) ([]FileInfo, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	gr, err := gzip.NewReader(file)
	if err == nil {
		defer gr.Close()
		return ExtractFilesFromTar(gr)
	}

	_, err = file.Seek(0, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to seek file: %w", err)
	}

	return ExtractFilesFromTar(file)
}

func ReadFileFromTar(blobPath, targetPath string) ([]byte, error) {
	file, err := os.Open(blobPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open tar: %w", err)
	}
	defer file.Close()

	gr, err := gzip.NewReader(file)
	if err != nil {
		file.Seek(0, 0)
		tr := tar.NewReader(file)
		for {
			header, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return nil, fmt.Errorf("failed to read tar header: %w", err)
			}
			path := normalizePath("/" + header.Name)
			if path != targetPath {
				continue
			}
			if header.Typeflag == tar.TypeSymlink || header.Typeflag == tar.TypeLink {
				return []byte(header.Linkname), nil
			}
			data := make([]byte, header.Size)
			_, err = io.ReadFull(tr, data)
			if err != nil {
				return nil, fmt.Errorf("failed to read file content: %w", err)
			}
			return data, nil
		}
		return nil, fmt.Errorf("file not found in tar: %s", targetPath)
	}
	defer gr.Close()

	tr := tar.NewReader(gr)
	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read tar header: %w", err)
		}
		path := normalizePath("/" + header.Name)
		if path != targetPath {
			continue
		}
		if header.Typeflag == tar.TypeSymlink || header.Typeflag == tar.TypeLink {
			return []byte(header.Linkname), nil
		}
		data := make([]byte, header.Size)
		_, err = io.ReadFull(tr, data)
		if err != nil {
			return nil, fmt.Errorf("failed to read file content: %w", err)
		}
		return data, nil
	}

	return nil, fmt.Errorf("file not found in tar: %s", targetPath)
}

func BuildFileTree(files []FileInfo) []*TreeNode {
	sortedFiles := make([]FileInfo, len(files))
	copy(sortedFiles, files)

	sort.Slice(sortedFiles, func(i, j int) bool {
		levelI := calculateLevel(normalizePath(sortedFiles[i].Path))
		levelJ := calculateLevel(normalizePath(sortedFiles[j].Path))
		if levelI != levelJ {
			return levelI < levelJ
		}
		return sortedFiles[i].Path < sortedFiles[j].Path
	})

	nodeMap := make(map[string]*TreeNode, len(files))
	var rootNodes []*TreeNode

	for _, f := range sortedFiles {
		normalizedPath := normalizePath(f.Path)
		level := calculateLevel(normalizedPath)
		node := &TreeNode{
			Name:       getBaseName(f.Path),
			Path:       normalizedPath,
			Type:       f.Type,
			Size:       f.Size,
			Mode:       f.Mode,
			ModeString: FormatMode(f.Mode, f.Type),
			Uid:        f.Uid,
			Gid:        f.Gid,
			Linkname:   f.Linkname,
			Level:      level,
			Children:   []*TreeNode{},
		}
		nodeMap[normalizedPath] = node

		parentPath := getParentPath(normalizedPath)
		if parentPath == "" {
			rootNodes = append(rootNodes, node)
		} else {
			if parent, ok := nodeMap[parentPath]; ok {
				parent.Children = append(parent.Children, node)
			} else {
				rootNodes = append(rootNodes, node)
			}
		}
	}

	return rootNodes
}

func MergeFiles(files []FileInfo) []FileInfo {
	seen := make(map[string]int, len(files))
	var result []FileInfo

	for _, f := range files {
		if existingIdx, exists := seen[f.Path]; exists {
			result[existingIdx] = f
		} else {
			seen[f.Path] = len(result)
			result = append(result, f)
		}
	}

	return result
}

func FormatMode(mode int64, fileType string) string {
	perms := mode & 0777

	var fileChar string
	switch fileType {
	case FileTypeDirectory:
		fileChar = "d"
	case FileTypeSymlink:
		fileChar = "l"
	case "device":
		if mode&0060000 != 0 {
			fileChar = "c"
		} else {
			fileChar = "b"
		}
	default:
		fileChar = "-"
	}

	owner := formatPermissionBits(int(perms >> 6))
	group := formatPermissionBits(int((perms >> 3) & 07))
	other := formatPermissionBits(int(perms & 07))

	return fileChar + owner + group + other
}

func formatPermissionBits(bits int) string {
	var result string
	if bits&4 != 0 {
		result += "r"
	} else {
		result += "-"
	}
	if bits&2 != 0 {
		result += "w"
	} else {
		result += "-"
	}
	if bits&1 != 0 {
		result += "x"
	} else {
		result += "-"
	}
	return result
}

func normalizePath(path string) string {
	if len(path) > 1 && path[len(path)-1] == '/' {
		return path[:len(path)-1]
	}
	return path
}

func calculateLevel(path string) int {
	if path == "/" {
		return 0
	}
	count := 0
	for i := 0; i < len(path); i++ {
		if path[i] == '/' {
			count++
		}
	}
	return count
}

func getBaseName(path string) string {
	if path == "/" || path == "" {
		return "/"
	}
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' {
			return path[i+1:]
		}
	}
	return path
}

func getParentPath(path string) string {
	if path == "/" || path == "" {
		return ""
	}
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' {
			if i == 0 {
				return ""
			}
			return path[:i]
		}
	}
	return ""
}

func splitPath(path string) []string {
	if path == "" || path == "/" {
		return []string{}
	}

	slashCount := 0
	for i := 0; i < len(path); i++ {
		if path[i] == '/' {
			slashCount++
		}
	}

	result := make([]string, 0, slashCount+1)
	start := 0
	for i := 0; i < len(path); i++ {
		if path[i] == '/' {
			if i > start {
				result = append(result, path[start:i])
			}
			start = i + 1
		}
	}
	if start < len(path) {
		result = append(result, path[start:])
	}
	return result
}


