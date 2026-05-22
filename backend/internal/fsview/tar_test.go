package fsview

import (
	"archive/tar"
	"bytes"
	"testing"
)

func TestExtractFilesFromTar(t *testing.T) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)

	files := []struct {
		name string
		body string
		dir  bool
	}{
		{"file1.txt", "hello world", false},
		{"file2.txt", "test data", false},
		{"subdir/", "", true},
		{"subdir/file3.txt", "nested", false},
	}

	for _, f := range files {
		if f.dir {
			tw.WriteHeader(&tar.Header{
				Name:     f.name,
				Mode:     0755,
				Typeflag: tar.TypeDir,
			})
		} else {
			tw.WriteHeader(&tar.Header{
				Name: f.name,
				Size: int64(len(f.body)),
				Mode: 0644,
			})
			tw.Write([]byte(f.body))
		}
	}
	tw.Close()

	filesOut, err := ExtractFilesFromTar(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatalf("ExtractFilesFromTar() error = %v", err)
	}

	if len(filesOut) != 4 {
		t.Errorf("Expected 4 files, got %d", len(filesOut))
	}

	fileMap := make(map[string]FileInfo)
	for _, f := range filesOut {
		fileMap[f.Path] = f
	}

	if _, ok := fileMap["/file1.txt"]; !ok {
		t.Error("Expected /file1.txt in files")
	}
	if fileMap["/file1.txt"].Type != "file" {
		t.Errorf("file1.txt type = %q, want file", fileMap["/file1.txt"].Type)
	}
	if fileMap["/subdir"].Type != "directory" {
		t.Errorf("subdir type = %q, want directory", fileMap["/subdir"].Type)
	}
}

func TestBuildFileTree(t *testing.T) {
	files := []FileInfo{
		{Path: "/", Type: "directory", Size: 0},
		{Path: "/bin", Type: "directory", Size: 4096},
		{Path: "/bin/sh", Type: "file", Size: 102400},
		{Path: "/etc", Type: "directory", Size: 4096},
		{Path: "/etc/nginx.conf", Type: "file", Size: 2048},
	}

	nodes := BuildFileTree(files)

	if len(nodes) == 0 {
		t.Fatal("Expected root nodes")
	}

	nodeMap := make(map[string]*TreeNode)
	var collectNodes func([]*TreeNode)
	collectNodes = func(n []*TreeNode) {
		for _, n := range n {
			nodeMap[n.Path] = n
			collectNodes(n.Children)
		}
	}
	collectNodes(nodes)

	if _, ok := nodeMap["/bin"]; !ok {
		t.Error("Expected /bin in tree")
	}
	if _, ok := nodeMap["/bin/sh"]; !ok {
		t.Error("Expected /bin/sh in tree")
	}

	binNode := nodeMap["/bin"]
	if len(binNode.Children) != 1 {
		t.Errorf("Expected 1 child in /bin, got %d", len(binNode.Children))
	}
	if binNode.Children[0].Name != "sh" {
		t.Errorf("Expected child name 'sh', got %q", binNode.Children[0].Name)
	}
}

func TestComputeDiff(t *testing.T) {
	previous := []FileInfo{
		{Path: "/file1.txt", Size: 100, Mode: 0644},
		{Path: "/file2.txt", Size: 200, Mode: 0644},
		{Path: "/old.txt", Size: 50, Mode: 0644},
	}

	current := []FileInfo{
		{Path: "/file1.txt", Size: 100, Mode: 0644},
		{Path: "/file2.txt", Size: 250, Mode: 0755},
		{Path: "/new.txt", Size: 300, Mode: 0644},
	}

	diff := ComputeDiff(previous, current)

	if len(diff.Added) != 1 {
		t.Errorf("Expected 1 added file, got %d", len(diff.Added))
	}
	if _, ok := diff.Added["/new.txt"]; !ok {
		t.Error("Expected /new.txt in added")
	}

	if len(diff.Modified) != 1 {
		t.Errorf("Expected 1 modified file, got %d", len(diff.Modified))
	}
	if _, ok := diff.Modified["/file2.txt"]; !ok {
		t.Error("Expected /file2.txt in modified")
	}

	if len(diff.Removed) != 1 {
		t.Errorf("Expected 1 removed file, got %d", len(diff.Removed))
	}
	if _, ok := diff.Removed["/old.txt"]; !ok {
		t.Error("Expected /old.txt in removed")
	}
}

func TestFilterNodes(t *testing.T) {
	nodes := []*TreeNode{
		{
			Name: "bin",
			Path: "/bin",
			Type: "directory",
			Children: []*TreeNode{
				{Name: "sh", Path: "/bin/sh", Type: "file"},
				{Name: "ls", Path: "/bin/ls", Type: "file"},
			},
		},
		{
			Name: "etc",
			Path: "/etc",
			Type: "directory",
			Children: []*TreeNode{
				{Name: "nginx.conf", Path: "/etc/nginx.conf", Type: "file"},
			},
		},
	}

	filtered := FilterNodes(nodes, "sh", "")
	if len(filtered) != 1 {
		t.Errorf("Expected 1 node, got %d", len(filtered))
	}

	filtered = FilterNodes(nodes, "", "file")
	if len(filtered) != 2 {
		t.Errorf("Expected 2 nodes, got %d", len(filtered))
	}

	filtered = FilterNodes(nodes, "nginx", "")
	if len(filtered) != 1 {
		t.Errorf("Expected 1 node, got %d", len(filtered))
	}
}

func TestIsTextFile(t *testing.T) {
	tests := []struct {
		filename string
		data     []byte
		expected bool
	}{
		{"nginx.conf", []byte("server { listen 80; }"), true},
		{"config.json", []byte(`{"key": "value"}`), true},
		{"script.sh", []byte("#!/bin/bash\necho hello"), true},
		{"binary", []byte{0x00, 0x01, 0x02, 0xFF}, false},
		{"data.txt", []byte("plain text content"), true},
		{"file.unknown", []byte("<?xml version=\"1.0\"?>"), true},
	}

	for _, tt := range tests {
		result := IsTextFile(tt.filename, tt.data)
		if result != tt.expected {
			t.Errorf("IsTextFile(%q, ...) = %v, want %v", tt.filename, result, tt.expected)
		}
	}
}

func TestFormatMode(t *testing.T) {
	tests := []struct {
		mode     int64
		fileType string
		expected string
	}{
		{493, "directory", "drwxr-xr-x"},
		{420, "file", "-rw-r--r--"},
		{511, "file", "-rwxrwxrwx"},
		{448, "directory", "drwx------"},
		{1023, "directory", "drwxrwxrwx"},
		{493, "file", "-rwxr-xr-x"},
		{420, "directory", "drw-r--r--"},
		{493, "symlink", "lrwxr-xr-x"},
		{420, "device", "brw-r--r--"},
	}

	for _, tt := range tests {
		result := FormatMode(tt.mode, tt.fileType)
		if result != tt.expected {
			t.Errorf("FormatMode(%d, %s) = %q, want %q", tt.mode, tt.fileType, result, tt.expected)
		}
	}
}
