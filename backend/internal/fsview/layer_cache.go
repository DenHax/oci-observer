package fsview

import "sync"

type cumulativeKey struct {
	manifestDigest string
	layerIndex     int
}

type CumulativeCache struct {
	mu   sync.RWMutex
	data map[cumulativeKey][]FileInfo
}

func NewCumulativeCache() *CumulativeCache {
	return &CumulativeCache{data: make(map[cumulativeKey][]FileInfo)}
}

func (c *CumulativeCache) Get(manifestDigest string, layerIndex int) ([]FileInfo, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	files, ok := c.data[cumulativeKey{manifestDigest, layerIndex}]
	return files, ok
}

func (c *CumulativeCache) Set(manifestDigest string, layerIndex int, files []FileInfo) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[cumulativeKey{manifestDigest, layerIndex}] = files
}

func (c *CumulativeCache) GetNearest(manifestDigest string, maxLayerIndex int) ([]FileInfo, int, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	bestIdx := -1
	var bestFiles []FileInfo
	for key, files := range c.data {
		if key.manifestDigest == manifestDigest && key.layerIndex <= maxLayerIndex && key.layerIndex > bestIdx {
			bestIdx = key.layerIndex
			bestFiles = files
		}
	}
	if bestIdx >= 0 {
		return bestFiles, bestIdx, true
	}
	return nil, 0, false
}

func (c *CumulativeCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data = make(map[cumulativeKey][]FileInfo)
}
