package main

import (
	"fmt"
	"sync"
	"time"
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

func (b *TokenBucket) AllowAt(now time.Time) bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	elapsed := now.Sub(b.lastRefill).Seconds()
	b.tokens = min(b.capacity, b.tokens+elapsed*b.refillRate)
	b.lastRefill = now

	if b.tokens >= 1 {
		b.tokens--
		return true
	}
	return false
}

func (b *TokenBucket) Allow() bool {
	return b.AllowAt(time.Now())
}

func main() {
	bucket := NewTokenBucket(5, 2)

	for i := 1; i <= 20; i++ {
		ok := bucket.Allow()
		fmt.Printf("request %2d  allowed=%-5v  tokens left=%.2f\n", i, ok, bucket.tokens)
		time.Sleep(100 * time.Millisecond)
	}
}
