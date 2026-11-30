package main

import (
	"context"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func newTestRedisLimiter(t *testing.T, capacity, refillRate float64) (*RedisLimiter, string) {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		t.Skip("set REDIS_ADDR to run Redis tests")
	}
	client := redis.NewClient(&redis.Options{Addr: addr})
	t.Cleanup(func() { client.Close() })

	key := fmt.Sprintf("%s-%d", t.Name(), time.Now().UnixNano())
	return NewRedisLimiter(client, capacity, refillRate), key
}

func TestRedisBurstThenReject(t *testing.T) {
	l, key := newTestRedisLimiter(t, 3, 0.001)
	ctx := context.Background()

	for i := 1; i <= 3; i++ {
		res, err := l.Allow(ctx, key)
		if err != nil {
			t.Fatal(err)
		}
		if !res.Allowed {
			t.Fatalf("request %d: want allowed, got rejected", i)
		}
		if res.Remaining != 3-i {
			t.Fatalf("request %d: want remaining %d, got %d", i, 3-i, res.Remaining)
		}
	}

	res, err := l.Allow(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	if res.Allowed {
		t.Fatal("request 4: want rejected, got allowed")
	}
	if res.RetryAfter <= 0 {
		t.Fatalf("request 4: want a positive RetryAfter, got %v", res.RetryAfter)
	}
}

func TestRedisSeparateKeys(t *testing.T) {
	l, key := newTestRedisLimiter(t, 1, 0.001)
	ctx := context.Background()

	l.Allow(ctx, key+"-alice")
	if res, _ := l.Allow(ctx, key+"-alice"); res.Allowed {
		t.Fatal("alice's 2nd request: want rejected, got allowed")
	}
	if res, _ := l.Allow(ctx, key+"-bob"); !res.Allowed {
		t.Fatal("bob's 1st request: want allowed, got rejected")
	}
}

func TestRedisConcurrentAllow(t *testing.T) {
	l, key := newTestRedisLimiter(t, 10, 0.001)
	ctx := context.Background()

	var allowed atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := l.Allow(ctx, key)
			if err != nil {
				t.Error(err)
				return
			}
			if res.Allowed {
				allowed.Add(1)
			}
		}()
	}
	wg.Wait()

	if got := allowed.Load(); got != 10 {
		t.Fatalf("allowed %d requests, want 10", got)
	}
}
