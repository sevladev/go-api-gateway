package cache

import (
	"context"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

type entry struct {
	Body       []byte
	StatusCode int
	Headers    http.Header
	CreatedAt  time.Time
}

type Cache struct {
	entries    map[string]*entry
	mu         sync.RWMutex
	ttl        time.Duration
	maxEntries int
}

func New(ttl time.Duration, maxEntries int) *Cache {
	return &Cache{
		entries:    make(map[string]*entry),
		ttl:        ttl,
		maxEntries: maxEntries,
	}
}

func (c *Cache) Get(key string) (*entry, bool) {
	c.mu.RLock()
	e, ok := c.entries[key]
	c.mu.RUnlock()

	if !ok {
		return nil, false
	}

	if time.Since(e.CreatedAt) > c.ttl {
		c.mu.Lock()
		delete(c.entries, key)
		c.mu.Unlock()
		return nil, false
	}

	return e, true
}

func (c *Cache) Set(key string, statusCode int, headers http.Header, body []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if len(c.entries) >= c.maxEntries {
		return
	}

	c.entries[key] = &entry{
		Body:       body,
		StatusCode: statusCode,
		Headers:    headers.Clone(),
		CreatedAt:  time.Now(),
	}
}

func (c *Cache) StartEviction(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.mu.Lock()
			now := time.Now()
			for k, e := range c.entries {
				if now.Sub(e.CreatedAt) > c.ttl {
					delete(c.entries, k)
				}
			}
			c.mu.Unlock()
		}
	}
}

func BuildKey(method string, path string, query string) string {
	if query == "" {
		return method + ":" + path
	}

	params := strings.Split(query, "&")
	sort.Strings(params)
	return method + ":" + path + "?" + strings.Join(params, "&")
}
