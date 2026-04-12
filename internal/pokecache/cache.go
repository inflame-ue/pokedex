package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	data     map[string]cacheEntry
	mu       sync.Mutex
	interval time.Duration
}

func NewCache(customInterval time.Duration) *Cache {
	newData := make(map[string]cacheEntry)
	newCache := Cache{
		data:     newData,
		interval: customInterval,
	}

	go newCache.reapLoop()

	return &newCache
}

func (cache *Cache) Add(key string, val []byte) {
	newCacheEntry := cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}

	cache.mu.Lock()
	cache.data[key] = newCacheEntry
	cache.mu.Unlock()
}

func (cache *Cache) Get(key string) ([]byte, bool) {
	cache.mu.Lock()
	value, ok := cache.data[key]
	cache.mu.Unlock()
	return value.val, ok
}

func (cache *Cache) reapLoop() {
	ticker := time.NewTicker(cache.interval)

	for range ticker.C {
		cache.mu.Lock()
		for key, entry := range cache.data {
			if time.Since(entry.createdAt) > cache.interval {
				delete(cache.data, key)
			}
		}
		cache.mu.Unlock()
	}
}
