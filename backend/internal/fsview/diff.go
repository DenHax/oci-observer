package fsview

import "strings"

type DiffResult struct {
	Added    map[string]FileInfo
	Modified map[string]FileInfo
	Removed  map[string]FileInfo
}

func ComputeDiff(previousFiles, currentFiles []FileInfo) *DiffResult {
	prevMap := make(map[string]FileInfo)
	for _, f := range previousFiles {
		prevMap[normalizePath(f.Path)] = f
	}

	currMap := make(map[string]FileInfo)
	for _, f := range currentFiles {
		currMap[normalizePath(f.Path)] = f
	}

	result := &DiffResult{
		Added:    make(map[string]FileInfo),
		Modified: make(map[string]FileInfo),
		Removed:  make(map[string]FileInfo),
	}

	for path, currFile := range currMap {
		normalizedPath := normalizePath(path)
		if prevFile, exists := prevMap[normalizedPath]; exists {
			if prevFile.Size != currFile.Size || prevFile.Mode != currFile.Mode || prevFile.Linkname != currFile.Linkname {
				result.Modified[normalizedPath] = currFile
			}
		} else {
			result.Added[normalizedPath] = currFile
		}
	}

	for path := range prevMap {
		normalizedPath := normalizePath(path)
		if _, exists := currMap[normalizedPath]; !exists {
			result.Removed[normalizedPath] = prevMap[path]
		}
	}

	return result
}

func ApplyChangeType(nodes []*TreeNode, diff *DiffResult) {
	for _, node := range nodes {
		applyChangeTypeToNode(node, diff)
	}
}

func applyChangeTypeToNode(node *TreeNode, diff *DiffResult) {
	if _, ok := diff.Added[node.Path]; ok {
		node.ChangeType = ChangeTypeAdded
	} else if _, ok := diff.Modified[node.Path]; ok {
		node.ChangeType = ChangeTypeModified
	} else if _, ok := diff.Removed[node.Path]; ok {
		node.ChangeType = ChangeTypeRemoved
	}

	for _, child := range node.Children {
		applyChangeTypeToNode(child, diff)
	}
}

func FilterNodes(nodes []*TreeNode, filter string, fileType string) []*TreeNode {
	if filter == "" && fileType == "" {
		return nodes
	}

	var result []*TreeNode
	for _, node := range nodes {
		filtered := filterNode(node, filter, fileType)
		if filtered != nil {
			result = append(result, filtered)
		}
	}
	return result
}

func filterNode(node *TreeNode, filter string, fileType string) *TreeNode {
	matchesFilter := filter == "" || containsIgnoreCase(node.Name, filter)
	matchesType := fileType == "" || fileType == "all" || node.Type == fileType

	var filteredChildren []*TreeNode
	for _, child := range node.Children {
		if fc := filterNode(child, filter, fileType); fc != nil {
			filteredChildren = append(filteredChildren, fc)
		}
	}

	if matchesFilter && matchesType {
		result := &TreeNode{
			Name:       node.Name,
			Path:       node.Path,
			Type:       node.Type,
			Size:       node.Size,
			Mode:       node.Mode,
			Uid:        node.Uid,
			Gid:        node.Gid,
			Level:      node.Level,
			ChangeType: node.ChangeType,
			Linkname:   node.Linkname,
			Children:   filteredChildren,
		}
		return result
	}

	if len(filteredChildren) > 0 {
		return &TreeNode{
			Name:       node.Name,
			Path:       node.Path,
			Type:       node.Type,
			Size:       node.Size,
			Mode:       node.Mode,
			Uid:        node.Uid,
			Gid:        node.Gid,
			Level:      node.Level,
			ChangeType: node.ChangeType,
			Linkname:   node.Linkname,
			Children:   filteredChildren,
		}
	}

	return nil
}

func containsIgnoreCase(s, substr string) bool {
	s = lower(s)
	substr = lower(substr)
	return len(s) >= len(substr) && (len(s) == len(substr) || containsSubstring(s, substr))
}

func lower(s string) string {
	result := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		result[i] = c
	}
	return string(result)
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func FilterNodesByChangeType(nodes []*TreeNode, changeType string) []*TreeNode {
	if changeType == "all" {
		changeType = "added,modified,removed"
	}
	if changeType == "" {
		return nodes
	}

	var result []*TreeNode
	for _, node := range nodes {
		filtered := filterByChangeType(node, changeType)
		if filtered != nil {
			result = append(result, filtered)
		}
	}
	return result
}

func filterByChangeType(node *TreeNode, changeTypes string) *TreeNode {
	types := parseChangeTypes(changeTypes)

	hasMatchingChild := false
	var filteredChildren []*TreeNode
	for _, child := range node.Children {
		if fc := filterByChangeType(child, changeTypes); fc != nil {
			hasMatchingChild = true
			filteredChildren = append(filteredChildren, fc)
		}
	}

	nodeMatches := false
	for _, t := range types {
		if node.ChangeType == t {
			nodeMatches = true
			break
		}
	}

	if nodeMatches || hasMatchingChild {
		result := &TreeNode{
			Name:       node.Name,
			Path:       node.Path,
			Type:       node.Type,
			Size:       node.Size,
			Mode:       node.Mode,
			Uid:        node.Uid,
			Gid:        node.Gid,
			Level:      node.Level,
			ChangeType: node.ChangeType,
			Linkname:   node.Linkname,
			Children:   filteredChildren,
		}
		return result
	}

	return nil
}

func parseChangeTypes(changeTypes string) []string {
	if changeTypes == "" {
		return nil
	}
	parts := strings.Split(changeTypes, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}

func BuildDiffTree(diff *DiffResult) []*TreeNode {
	var allFiles []FileInfo
	dirPaths := make(map[string]bool)

	addFile := func(f FileInfo) {
		f.Type = FileTypeFile
		normalizedPath := normalizePath(f.Path)
		f.Path = normalizedPath
		allFiles = append(allFiles, f)
		path := normalizedPath
		for {
			parent := getParentPath(path)
			if parent == "" {
				break
			}
			if !dirPaths[parent] {
				dirPaths[parent] = true
				allFiles = append(allFiles, FileInfo{
					Name: getBaseName(parent),
					Path: parent,
					Type: FileTypeDirectory,
				})
			}
			path = parent
		}
	}

	for _, f := range diff.Added {
		addFile(f)
	}
	for _, f := range diff.Modified {
		addFile(f)
	}
	for _, f := range diff.Removed {
		addFile(f)
	}

	return BuildFileTree(allFiles)
}
