package cache

import (
	"sync"
	"time"
)


type CacheItem struct {
	Value      interface{}
	Expiration time.Time
}


type MemoryCache struct {
	items map[string]CacheItem
	mu    sync.RWMutex
}


func NewMemoryCache() *MemoryCache {
	cache := &MemoryCache{
		items: make(map[string]CacheItem),
	}

	
	go cache.cleanupLoop()

	return cache
}


func (c *MemoryCache) Set(key string, value interface{}, expiration time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	var exp time.Time
	if expiration > 0 {
		exp = time.Now().Add(expiration)
	}

	c.items[key] = CacheItem{
		Value:      value,
		Expiration: exp,
	}
}


func (c *MemoryCache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, found := c.items[key]
	if !found {
		return nil, false
	}

	
	if !item.Expiration.IsZero() && time.Now().After(item.Expiration) {
		return nil, false
	}

	return item.Value, true
}


func (c *MemoryCache) GetBool(key string) (bool, bool) {
	value, found := c.Get(key)
	if !found {
		return false, false
	}
	boolVal, ok := value.(bool)
	return boolVal, ok
}


func (c *MemoryCache) GetString(key string) (string, bool) {
	value, found := c.Get(key)
	if !found {
		return "", false
	}
	strVal, ok := value.(string)
	return strVal, ok
}


func (c *MemoryCache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.items, key)
}


func (c *MemoryCache) Exists(key string) bool {
	_, found := c.Get(key)
	return found
}


func (c *MemoryCache) cleanupLoop() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		c.cleanup()
	}
}


func (c *MemoryCache) cleanup() {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	for key, item := range c.items {
		if !item.Expiration.IsZero() && now.After(item.Expiration) {
			delete(c.items, key)
		}
	}
}


func (c *MemoryCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items = make(map[string]CacheItem)
}


func (c *MemoryCache) Count() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.items)
}
