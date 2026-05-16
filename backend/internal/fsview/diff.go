package fsview

type DiffResult struct {
	Added    map[string]FileInfo
	Modified map[string]FileInfo
	Removed  map[string]FileInfo
}

func ComputeDiff(previousFiles, currentFiles []FileInfo) *DiffResult {
	prevMap := make(map[string]FileInfo)
	for _, f := range previousFiles {
		prevMap[f.Path] = f
	}

	currMap := make(map[string]FileInfo)
	for _, f := range currentFiles {
		currMap[f.Path] = f
	}

	result := &DiffResult{
		Added:    make(map[string]FileInfo),
		Modified: make(map[string]FileInfo),
		Removed:  make(map[string]FileInfo),
	}

	for path, currFile := range currMap {
		if prevFile, exists := prevMap[path]; exists {
			if prevFile.Size != currFile.Size || prevFile.Mode != currFile.Mode {
				result.Modified[path] = currFile
			}
		} else {
			result.Added[path] = currFile
		}
	}

	for path := range prevMap {
		if _, exists := currMap[path]; !exists {
			result.Removed[path] = prevMap[path]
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
			Name:         node.Name,
			Path:         node.Path,
			Type:         node.Type,
			Size:         node.Size,
			Mode:         node.Mode,
			Uid:          node.Uid,
			Gid:          node.Gid,
			Level:        node.Level,
			ChangeType:   node.ChangeType,
			Children:     filteredChildren,
		}
		return result
	}

	if len(filteredChildren) > 0 {
		return &TreeNode{
			Name:         node.Name,
			Path:         node.Path,
			Type:         node.Type,
			Size:         node.Size,
			Mode:         node.Mode,
			Uid:          node.Uid,
			Gid:          node.Gid,
			Level:        node.Level,
			ChangeType:   node.ChangeType,
			Children:     filteredChildren,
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