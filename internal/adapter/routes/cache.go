package routes

import (
	"context"
	"strings"
	"sync"
	"time"
)

// Cached merkt sich Strecken, damit jede nur einmal bei Google bezahlt wird.
type Cached struct {
	next    Estimator
	ttl     time.Duration
	maxSize int
	now     func() time.Time

	mu      sync.Mutex
	entries map[string]cacheEntry
}

type cacheEntry struct {
	est     Estimate
	expires time.Time
}

func NewCached(next Estimator, ttl time.Duration, maxSize int) *Cached {
	return &Cached{next: next, ttl: ttl, maxSize: maxSize, now: time.Now, entries: map[string]cacheEntry{}}
}

func (c *Cached) Estimate(ctx context.Context, origin, destination string) (Estimate, error) {
	key := cacheKey(origin) + "\x00" + cacheKey(destination)
	now := c.now()

	c.mu.Lock()
	e, ok := c.entries[key]
	c.mu.Unlock()
	if ok && now.Before(e.expires) {
		return e.est, nil
	}

	est, err := c.next.Estimate(ctx, origin, destination)
	if err != nil {
		return est, err
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.entries) >= c.maxSize {
		c.evict(now)
	}
	c.entries[key] = cacheEntry{est: est, expires: now.Add(c.ttl)}
	return est, nil
}

func (c *Cached) evict(now time.Time) {
	for k, e := range c.entries {
		if !now.Before(e.expires) {
			delete(c.entries, k)
		}
	}
	if len(c.entries) >= c.maxSize {
		clear(c.entries)
	}
}

func cacheKey(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}
