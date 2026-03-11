package registry

import (
	"testing"
)

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		name     string
		bytes    int64
		expected string
	}{
		{"zero", 0, "0 B"},
		{"bytes", 500, "500 B"},
		{"kilobytes", 1024, "1.0 KB"},
		{"kilobytes_and_half", 1536, "1.5 KB"},
		{"megabytes", 1048576, "1.0 MB"},
		{"gigabytes", 1073741824, "1.0 GB"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatBytes(tt.bytes)
			if result != tt.expected {
				t.Errorf("formatBytes(%d) = %s, want %s", tt.bytes, result, tt.expected)
			}
		})
	}
}

func TestGroupRepositories(t *testing.T) {
	c := &ZotClient{}

	tests := []struct {
		name     string
		repos    []string
		expected []repoGroup
	}{
		{
			name:     "empty",
			repos:    []string{},
			expected: []repoGroup{},
		},
		{
			name:  "single repository",
			repos: []string{"alpine"},
			expected: []repoGroup{
				{name: "alpine", path: "alpine", groupType: "repository", repoCount: 1},
			},
		},
		{
			name:  "nested repositories",
			repos: []string{"library/alpine", "library/ubuntu", "library/nginx"},
			expected: []repoGroup{
				{name: "library", path: "library", groupType: "directory", repoCount: 3},
			},
		},
		{
			name:  "mixed repositories",
			repos: []string{"alpine", "library/alpine", "library/ubuntu"},
			expected: []repoGroup{
				{name: "alpine", path: "alpine", groupType: "repository", repoCount: 1},
				{name: "library", path: "library", groupType: "directory", repoCount: 2},
			},
		},
		{
			name:  "deeply nested",
			repos: []string{"a/b/c", "a/b/d", "a/e"},
			expected: []repoGroup{
				{name: "a", path: "a", groupType: "directory", repoCount: 3},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := c.groupRepositories(tt.repos)
			if len(result) != len(tt.expected) {
				t.Errorf("groupRepositories() returned %d groups, want %d", len(result), len(tt.expected))
				return
			}
			for i, exp := range tt.expected {
				if result[i].name != exp.name {
					t.Errorf("groupRepositorie[%d].name = %s, want %s", i, result[i].name, exp.name)
				}
				if result[i].groupType != exp.groupType {
					t.Errorf("groupRepositorie[%d].groupType = %s, want %s", i, result[i].groupType, exp.groupType)
				}
				if result[i].repoCount != exp.repoCount {
					t.Errorf("groupRepositorie[%d].repoCount = %d, want %d", i, result[i].repoCount, exp.repoCount)
				}
			}
		})
	}
}
