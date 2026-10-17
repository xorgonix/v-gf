package ratelimit

import (
	"testing"
	"time"
)

func TestAllowBurstThenDeny(t *testing.T) {
	l := New(1, time.Hour, 3)
	key := "user:abc"

	for i := 0; i < 3; i++ {
		if !l.Allow(key) {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}
	if l.Allow(key) {
		t.Fatal("4th request should be denied")
	}
	if !l.Allow("other-key") {
		t.Fatal("independent key should be allowed")
	}
}

func TestRefillOverTime(t *testing.T) {
	start := time.Unix(1700000000, 0)
	current := start
	l := New(60, time.Minute, 1) // 1 token/sec
	l.now = func() time.Time { return current }
	key := "user:abc"

	if !l.Allow(key) {
		t.Fatal("first request should be allowed")
	}
	if l.Allow(key) {
		t.Fatal("second immediate request should be denied")
	}

	current = start.Add(2 * time.Second)
	if !l.Allow(key) {
		t.Fatal("request after refill should be allowed")
	}
	if l.Allow(key) {
		t.Fatal("burst exhausted again")
	}
}

func TestPruneDropsIdleBuckets(t *testing.T) {
	start := time.Unix(1700000000, 0)
	current := start
	l := New(1, time.Minute, 1) // refill: 1 token / 60s
	l.now = func() time.Time { return current }

	// fill the map past the prune threshold
	for i := 0; i < 10001; i++ {
		l.Allow(string(rune('a'+i%26)) + string(rune(i)))
	}
	if len(l.buckets) < 10000 {
		t.Fatalf("expected buckets to be populated, got %d", len(l.buckets))
	}

	current = start.Add(10 * time.Hour)
	l.Allow("trigger-prune")
	if len(l.buckets) >= 10000 {
		t.Fatalf("expected idle buckets to be pruned, got %d", len(l.buckets))
	}
}
