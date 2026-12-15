package pokeapi

import (
	"slices"
	"sync"
	"time"
)

type Cache struct {
	mu       sync.RWMutex
	data     map[string]cacheEntry
	interval time.Duration
	stop     chan struct{}
	once     sync.Once
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) *Cache {
	if interval <= 0 {
		panic("pokeapi: cache interval must be positive")
	}

	// Build the cache FIRST, then start the goroutine.
	c := &Cache{
		data:     make(map[string]cacheEntry),
		interval: interval,
		stop:     make(chan struct{}),
	}

	go c.reapLoop()

	return c
}

// Close stops the reaper goroutine. Safe to call more than once.
func (c *Cache) Close() {
	c.once.Do(func() { close(c.stop) })
}

func (c *Cache) Add(key string, val []byte) {
	entry := cacheEntry{
		createdAt: time.Now(),
		val:       slices.Clone(val), // own our bytes
	}

	c.mu.Lock()
	c.data[key] = entry
	c.mu.Unlock()
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.RLock()
	entry, ok := c.data[key]
	c.mu.RUnlock()

	if !ok {
		return nil, false
	}

	// Expired but not yet reaped still counts as a miss.
	if time.Since(entry.createdAt) > c.interval {
		return nil, false
	}

	return slices.Clone(entry.val), true // hand out a copy
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.reap()
		case <-c.stop:
			return
		}
	}
}

func (c *Cache) reap() {
	c.mu.Lock()
	defer c.mu.Unlock()

	for key, entry := range c.data {
		if time.Since(entry.createdAt) > c.interval {
			delete(c.data, key)
		}
	}
}
