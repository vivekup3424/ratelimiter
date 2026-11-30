package main

import (
	"context"
	_ "embed"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

//go:embed token_bucket.lua
var tokenBucketLua string

var tokenBucketScript = redis.NewScript(tokenBucketLua)

type RedisLimiter struct {
	client     *redis.Client
	capacity   float64
	refillRate float64
}

func NewRedisLimiter(client *redis.Client, capacity, refillRate float64) *RedisLimiter {
	return &RedisLimiter{
		client:     client,
		capacity:   capacity,
		refillRate: refillRate,
	}
}

func (l *RedisLimiter) Allow(ctx context.Context, key string) (Result, error) {
	vals, err := tokenBucketScript.Run(ctx, l.client, []string{"ratelimit:" + key}, l.capacity, l.refillRate).Slice()
	if err != nil {
		return Result{}, fmt.Errorf("redis token bucket: %w", err)
	}

	tokens, err := parseFloat(vals[1])
	if err != nil {
		return Result{}, err
	}
	retryAfter, err := parseFloat(vals[2])
	if err != nil {
		return Result{}, err
	}
	resetAfter, err := parseFloat(vals[3])
	if err != nil {
		return Result{}, err
	}

	return Result{
		Allowed:    vals[0].(int64) == 1,
		Limit:      int(l.capacity),
		Remaining:  int(tokens),
		RetryAfter: seconds(retryAfter),
		ResetAfter: seconds(resetAfter),
	}, nil
}

func parseFloat(v any) (float64, error) {
	s, ok := v.(string)
	if !ok {
		return 0, fmt.Errorf("redis token bucket: unexpected value %v", v)
	}
	return strconv.ParseFloat(s, 64)
}

func seconds(s float64) time.Duration {
	return time.Duration(s * float64(time.Second))
}
