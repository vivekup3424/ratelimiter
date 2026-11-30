// A tiny token bucket simulation.
//
// The idea: a bucket holds up to `capacity` tokens. Tokens drip back in at
// `refillRate` tokens per second. Every request takes one token. If the
// bucket is empty, the request is rejected.
package main

import (
	"fmt"
	"time"
)

type TokenBucket struct {
	capacity   float64   // most tokens the bucket can hold (the burst size)
	tokens     float64   // tokens available right now
	refillRate float64   // tokens added per second
	lastRefill time.Time // when we last topped the bucket up
}

func NewTokenBucket(capacity, refillRate float64) *TokenBucket {
	return &TokenBucket{
		capacity:   capacity,
		tokens:     capacity, // start full
		refillRate: refillRate,
		lastRefill: time.Now(),
	}
}

func (b *TokenBucket) refill() {
	now := time.Now()
	elapsed := now.Sub(b.lastRefill).Seconds()
	b.tokens = min(b.capacity, b.tokens+elapsed*b.refillRate)
	b.lastRefill = now
}

func (b *TokenBucket) Allow() bool {
	b.refill()
	if b.tokens >= 1 {
		b.tokens--
		return true
	}
	return false
}

func main() {
	bucket := NewTokenBucket(5, 2)

	for i := 1; i <= 20; i++ {
		ok := bucket.Allow()
		fmt.Printf("request %2d  allowed=%-5v  tokens left=%.2f\n", i, ok, bucket.tokens)
		time.Sleep(100 * time.Millisecond)
	}
}
