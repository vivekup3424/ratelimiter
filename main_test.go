package main

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestBurstThenReject(t *testing.T) {
	b := NewTokenBucket(3, 1)
	start := b.lastRefill

	for i := 1; i <= 3; i++ {
		if !b.AllowAt(start) {
			t.Fatalf("request %d: want allowed, got rejected", i)
		}
	}

	if b.AllowAt(start) {
		t.Fatal("request 4: want rejected, got allowed")
	}
}

func TestRefill(t *testing.T) {
	b := NewTokenBucket(3, 1)
	start := b.lastRefill

	for i := 0; i < 3; i++ {
		b.AllowAt(start)
	}

	if b.AllowAt(start.Add(500 * time.Millisecond)) {
		t.Fatal("after 0.5s: want rejected, got allowed")
	}

	if !b.AllowAt(start.Add(1 * time.Second)) {
		t.Fatal("after 1s: want allowed, got rejected")
	}

	if b.AllowAt(start.Add(1 * time.Second)) {
		t.Fatal("after 1s, second request: want rejected, got allowed")
	}
}

func TestConcurrentAllow(t *testing.T) {
	b := NewTokenBucket(10, 1)
	start := b.lastRefill

	var allowed atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if b.AllowAt(start) {
				allowed.Add(1)
			}
		}()
	}
	wg.Wait()

	if got := allowed.Load(); got != 10 {
		t.Fatalf("allowed %d requests, want 10", got)
	}
}

func TestLimiterSeparateKeys(t *testing.T) {
	l := NewLimiter(2, 1)

	l.Allow("alice")
	l.Allow("alice")
	if l.Allow("alice") {
		t.Fatal("alice's 3rd request: want rejected, got allowed")
	}

	if !l.Allow("bob") {
		t.Fatal("bob's 1st request: want allowed, got rejected")
	}
}

func TestCleanupRemovesFullBuckets(t *testing.T) {
	l := NewLimiter(2, 1)
	l.Allow("alice")
	l.Allow("alice")
	start := l.buckets["alice"].lastRefill

	l.Cleanup(start.Add(1 * time.Second))
	if _, ok := l.buckets["alice"]; !ok {
		t.Fatal("after 1s: alice's bucket is not full yet, want kept")
	}

	l.Cleanup(start.Add(2 * time.Second))
	if _, ok := l.buckets["alice"]; ok {
		t.Fatal("after 2s: alice's bucket is full again, want removed")
	}
}
