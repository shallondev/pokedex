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
	interval time.Duration
	mu       sync.Mutex
}

func NewCache(interval time.Duration) *Cache {
	// 1. Create a new Cache struct
	//    - Initialize the map with make()
	//    - Store the interval
	c := &Cache{
		data:     make(map[string]cacheEntry),
		interval: interval,
	}

	// 2. Start the reap loop in a goroutine
	go c.reapLoop()

	// 3. Return a pointer to the cache
	return c
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	data, ok := c.data[key]
	if !ok {
		return nil, false
	}
	return data.val, true
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	for range ticker.C {
		// This runs every time the ticker "ticks"
		c.mu.Lock()

		for key, data := range c.data {
			// Check if data is too "old"
			if time.Since(data.createdAt) > c.interval {
				delete(c.data, key)
			}
		}

		c.mu.Unlock()
	}
}
