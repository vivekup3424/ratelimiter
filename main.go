package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

type TokenBucket struct {
	mu         sync.Mutex
	capacity   float64
	tokens     float64
	refillRate float64
	lastRefill time.Time
}

func NewTokenBucket(capacity, refillRate float64) *TokenBucket {
	return &TokenBucket{
		capacity:   capacity,
		tokens:     capacity,
		refillRate: refillRate,
		lastRefill: time.Now(),
	}
}

type Result struct {
	Allowed    bool
	Limit      int
	Remaining  int
	RetryAfter time.Duration
	ResetAfter time.Duration
}

func (b *TokenBucket) AllowAt(now time.Time) Result {
	b.mu.Lock()
	defer b.mu.Unlock()

	elapsed := now.Sub(b.lastRefill).Seconds()
	b.tokens = min(b.capacity, b.tokens+elapsed*b.refillRate)
	b.lastRefill = now

	res := Result{Limit: int(b.capacity)}
	if b.tokens >= 1 {
		b.tokens--
		res.Allowed = true
	} else {
		res.RetryAfter = b.timeToRefill(1 - b.tokens)
	}
	res.Remaining = int(b.tokens)
	res.ResetAfter = b.timeToRefill(b.capacity - b.tokens)
	return res
}

func (b *TokenBucket) timeToRefill(tokens float64) time.Duration {
	return time.Duration(tokens / b.refillRate * float64(time.Second))
}

func (b *TokenBucket) Allow() Result {
	return b.AllowAt(time.Now())
}

func (b *TokenBucket) IsFullAt(now time.Time) bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	elapsed := now.Sub(b.lastRefill).Seconds()
	return b.tokens+elapsed*b.refillRate >= b.capacity
}

type Limiter struct {
	mu         sync.Mutex
	buckets    map[string]*TokenBucket
	capacity   float64
	refillRate float64
}

func NewLimiter(capacity, refillRate float64) *Limiter {
	return &Limiter{
		buckets:    make(map[string]*TokenBucket),
		capacity:   capacity,
		refillRate: refillRate,
	}
}

func (l *Limiter) Allow(key string) Result {
	l.mu.Lock()
	b, ok := l.buckets[key]
	if !ok {
		b = NewTokenBucket(l.capacity, l.refillRate)
		l.buckets[key] = b
	}
	l.mu.Unlock()

	return b.Allow()
}

func (l *Limiter) Cleanup(now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()

	for key, b := range l.buckets {
		if b.IsFullAt(now) {
			delete(l.buckets, key)
		}
	}
}

func ceilSeconds(d time.Duration) int {
	return int(math.Ceil(d.Seconds()))
}

func main() {
	var allow func(ctx context.Context, key string) (Result, error)

	if addr := os.Getenv("REDIS_ADDR"); addr != "" {
		rl := NewRedisLimiter(redis.NewClient(&redis.Options{Addr: addr}), 5, 1)
		allow = rl.Allow
		fmt.Println("using redis at", addr)
	} else {
		limiter := NewLimiter(5, 1)
		go func() {
			for range time.Tick(time.Minute) {
				limiter.Cleanup(time.Now())
			}
		}()
		allow = func(_ context.Context, key string) (Result, error) {
			return limiter.Allow(key), nil
		}
		fmt.Println("using in-memory buckets")
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}

		res, err := allow(r.Context(), ip)
		if err != nil {
			log.Printf("rate limiter: %v", err)
			http.Error(w, "rate limiter unavailable", http.StatusServiceUnavailable)
			return
		}

		h := w.Header()
		h.Set("X-RateLimit-Limit", strconv.Itoa(res.Limit))
		h.Set("X-RateLimit-Remaining", strconv.Itoa(res.Remaining))
		h.Set("X-RateLimit-Reset", strconv.Itoa(ceilSeconds(res.ResetAfter)))

		if !res.Allowed {
			h.Set("Retry-After", strconv.Itoa(ceilSeconds(res.RetryAfter)))
			http.Error(w, "too many requests", http.StatusTooManyRequests)
			return
		}
		fmt.Fprintln(w, "ok")
	})

	fmt.Println("listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
