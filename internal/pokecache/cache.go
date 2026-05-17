package pokecache

import (
	"time"
	"sync"
)

type Cache struct {
	Cache 		map[string]cacheEntry
	interval	time.Duration
	mu			*sync.RWMutex
}

func NewCache(interval time.Duration) Cache {
	cache := make(map[string]cacheEntry)
	res := Cache{
		Cache: cache, 
		interval : interval,
		mu : &sync.RWMutex{},
	}

	go res.reapLoop()

	return res
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	entry := CreateCacheEntry(val)
	c.Cache[key] = entry
	defer c.mu.Unlock()
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.RLock()
	res, exists := c.Cache[key]
	defer c.mu.RUnlock()
	return res.val, exists
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	for range ticker.C {
		c.reap()
		//fmt.Println(t)
	}
	defer ticker.Stop()	
}

func (c *Cache) reap() {
	c.mu.Lock()
	curTime := time.Now()
	for key, entry := range c.Cache {
		timeAlive := curTime.Sub(entry.createdAt)
		if timeAlive > c.interval {
			delete(c.Cache, key)
		}
	}
	defer c.mu.Unlock()
}

