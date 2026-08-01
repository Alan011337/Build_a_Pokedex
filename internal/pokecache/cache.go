package pokecache


import (
	"sync"
	"time"
)


type Cache struct {
	cacheentry_map map[string]cacheEntry
	mutex sync.Mutex
}


type cacheEntry struct {
	createdAt time.Time
	val []byte
}


func NewCache(interval time.Duration) *Cache {
	cache := &Cache{
		cacheentry_map: make(map[string]cacheEntry),
	}
	go cache.reapLoop(interval)
	return cache
}


func (c *Cache) Add(key string, val []byte) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	cacheentry := cacheEntry{
		createdAt: time.Now(),
		val: val,
	}
	c.cacheentry_map[key] = cacheentry
}


func (c *Cache) Get(key string) ([]byte, bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if cacheentry, ok := c.cacheentry_map[key]; ok {
		return cacheentry.val, true
	} else {
		return nil, false
	}
}


func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)

	for range ticker.C {
		c.mutex.Lock()
		for key, entry := range c.cacheentry_map {
			if time.Since(entry.createdAt) > interval {
				delete(c.cacheentry_map, key)
			}
		}
		c.mutex.Unlock()
	}
}