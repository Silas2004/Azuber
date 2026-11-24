package routes

import (
	"context"
	"strings"
	"sync"
	"time"
)

// Cached merkt sich Ergebnisse eines Estimators, damit dieselbe Strecke nicht bei jedem Aufruf
// erneut (kostenpflichtig) bei Google abgefragt wird. Fehler werden nicht gecacht.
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

// NewCached: ttl = wie lange ein Ergebnis gilt, maxSize = maximale Anzahl Strecken im Speicher.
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

// evict entfernt abgelaufene Einträge. Reicht das nicht, wird der Cache geleert –
// einfacher als LRU und bei der Größe einer Schul-App völlig ausreichend.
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

// cacheKey: Groß-/Kleinschreibung und doppelte Leerzeichen sollen keinen neuen Abruf auslösen.
func cacheKey(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}
