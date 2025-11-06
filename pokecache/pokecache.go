package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	cacheMap map[string]cacheEntry
	mu       sync.RWMutex
	interval time.Duration
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) *Cache {
	cache := Cache{
		cacheMap: make(map[string]cacheEntry),
		interval: interval,
	}

	go cache.reapLoop()

	return &cache
}

func (c *Cache) Add(key *string, val []byte) {
	c.mu.Lock()
	c.cacheMap[*key] = cacheEntry{time.Now(), val}
	c.mu.Unlock()
}

func (c *Cache) Get(key *string) ([]byte, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	entry, exists := c.cacheMap[*key]
	if exists {
		return entry.val, true
	}
	return nil, false
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()

		for key, value := range c.cacheMap {
			now := time.Now()
			if now.Sub(value.createdAt) > c.interval {
				delete(c.cacheMap, key)
			}
		}

		c.mu.Unlock()
	}
}
