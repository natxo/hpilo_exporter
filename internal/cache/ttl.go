package cache

import (
	"sync"
	"time"
)

// entry stores cached data and its expiry time
type entry struct {
	data   interface{}
	expiry time.Time
}

// Cache implements a thread-safe TTL cache
type Cache struct {
	mu  sync.RWMutex
	ttl time.Duration
	m   map[string]entry
}

// New creates a new cache with TTL
func New(ttl time.Duration) *Cache {
	return &Cache{
		ttl: ttl,
		m:   make(map[string]entry),
	}
}

// Get returns cached value if valid
func (c *Cache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.m[key]
	if !ok || time.Now().After(e.expiry) {
		return nil, false
	}
	return e.data, true
}

// Set stores a value with TTL
func (c *Cache) Set(key string, val interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[key] = entry{data: val, expiry: time.Now().Add(c.ttl)}
}
