package fsview

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
)

type FileInfo struct {
	Name     string
	Path     string
	Type     string
	Size     int64
	Mode     int64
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

		files = append(files, FileInfo{
			Name:     header.Name,
			Path:     "/" + header.Name,
			Type:     fileType,
			Size:     header.Size,
			Mode:     int64(header.Mode),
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

func BuildFileTree(files []FileInfo) []*TreeNode {
	nodeMap := make(map[string]*TreeNode)
	var rootNodes []*TreeNode

	for _, f := range files {
		node := &TreeNode{
			Name:     getBaseName(f.Path),
			Path:     f.Path,
			Type:     f.Type,
			Size:     f.Size,
			Mode:     f.Mode,
			Children: []*TreeNode{},
		}
		nodeMap[f.Path] = node

		parentPath := getParentPath(f.Path)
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

func getBaseName(path string) string {
	if path == "/" {
		return "/"
	}
	parts := splitPath(path)
	if len(parts) == 0 {
		return path
	}
	return parts[len(parts)-1]
}

func getParentPath(path string) string {
	if path == "/" {
		return ""
	}
	parts := splitPath(path)
	if len(parts) <= 1 {
		return ""
	}
	return "/" + joinPath(parts[:len(parts)-1])
}

func splitPath(path string) []string {
	if path == "" || path == "/" {
		return []string{}
	}
	var result []string
	current := ""
	for _, c := range path {
		if c == '/' {
			if current != "" {
				result = append(result, current)
				current = ""
			}
		} else {
			current += string(c)
		}
	}
	if current != "" {
		result = append(result, current)
	}
	return result
}

func joinPath(parts []string) string {
	if len(parts) == 0 {
		return ""
	}
	result := parts[0]
	for i := 1; i < len(parts); i++ {
		result += "/" + parts[i]
	}
	return result
}