package routes

import (
	"context"
	"errors"
	"testing"
	"time"
)

type countingEstimator struct {
	calls int
	err   error
}

func (c *countingEstimator) Estimate(context.Context, string, string) (Estimate, error) {
	c.calls++
	return Estimate{DistanceM: 1000, DurationS: 60}, c.err
}

func TestCached(t *testing.T) {
	ctx := context.Background()
	next := &countingEstimator{}
	c := NewCached(next, time.Hour, 10)
	now := time.Now()
	c.now = func() time.Time { return now }

	_, _ = c.Estimate(ctx, "Paderborn", "ATIW")
	_, _ = c.Estimate(ctx, "  paderborn ", "atiw") // gleiche Strecke, andere Schreibweise
	if next.calls != 1 {
		t.Fatalf("calls = %d, want 1 (Cache-Treffer erwartet)", next.calls)
	}

	now = now.Add(2 * time.Hour) // abgelaufen
	_, _ = c.Estimate(ctx, "Paderborn", "ATIW")
	if next.calls != 2 {
		t.Fatalf("calls = %d, want 2 (abgelaufen)", next.calls)
	}
}

func TestCachedSkipsErrors(t *testing.T) {
	next := &countingEstimator{err: errors.New("google down")}
	c := NewCached(next, time.Hour, 10)
	for range 2 {
		if _, err := c.Estimate(context.Background(), "A", "B"); err == nil {
			t.Fatal("Fehler erwartet")
		}
	}
	if next.calls != 2 {
		t.Errorf("calls = %d, want 2 (Fehler nicht cachen)", next.calls)
	}
}

func TestCachedBounded(t *testing.T) {
	c := NewCached(&countingEstimator{}, time.Hour, 3)
	for _, dest := range []string{"A", "B", "C", "D", "E"} {
		_, _ = c.Estimate(context.Background(), "X", dest)
	}
	if len(c.entries) > 3 {
		t.Errorf("entries = %d, want ≤ 3", len(c.entries))
	}
}
