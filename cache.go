package main

import (
	"container/list"
	"sync"
	"time"
)

type cacheEntry struct {
	key     string
	result  ImageResult
	expires time.Time
}

type resultCache struct {
	mu      sync.Mutex
	entries map[string]*list.Element
	order   *list.List
	max     int
	ttl     time.Duration
}

func newResultCache(max int, ttl time.Duration) *resultCache {
	return &resultCache{entries: map[string]*list.Element{}, order: list.New(), max: max, ttl: ttl}
}

func (c *resultCache) get(key string) (ImageResult, bool) {
	if c == nil || c.max == 0 || c.ttl <= 0 {
		return ImageResult{}, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	element, ok := c.entries[key]
	if !ok {
		return ImageResult{}, false
	}
	entry := element.Value.(*cacheEntry)
	if time.Now().After(entry.expires) {
		c.order.Remove(element)
		delete(c.entries, key)
		return ImageResult{}, false
	}
	c.order.MoveToFront(element)
	return entry.result, true
}

func (c *resultCache) put(key string, result ImageResult) {
	if c == nil || c.max == 0 || c.ttl <= 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if element, ok := c.entries[key]; ok {
		entry := element.Value.(*cacheEntry)
		entry.result = result
		entry.expires = time.Now().Add(c.ttl)
		c.order.MoveToFront(element)
		return
	}
	element := c.order.PushFront(&cacheEntry{key: key, result: result, expires: time.Now().Add(c.ttl)})
	c.entries[key] = element
	for c.order.Len() > c.max {
		last := c.order.Back()
		if last == nil {
			break
		}
		entry := last.Value.(*cacheEntry)
		c.order.Remove(last)
		delete(c.entries, entry.key)
	}
}
