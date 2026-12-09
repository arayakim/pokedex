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
    data map[string]cacheEntry
    mu   sync.Mutex
}

func NewCache(interval time.Duration) Cache {
    data := make(map[string]cacheEntry)

    cache := Cache{
        data: data,
    }

    go cache.reapLoop(interval)

    return cache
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

    entry, ok := c.data[key]
    return entry.val, ok
}

func (c *Cache) reapLoop(interval time.Duration) {
    ticker := time.NewTicker(interval)
    defer ticker.Stop()

    for range ticker.C {
        c.mu.Lock()

        for key, entry := range c.data {
            if time.Since(entry.createdAt) > interval {
                delete(c.data, key)
            }
        }

        c.mu.Unlock()
    }
}
