# Roadmap: make the repo match the resume

The resume lists this project as:

> **Distributed Rate Limiter** (Go, Redis, Docker)
> - Sliding-window and token-bucket rate limiting backed by Redis, with atomic check-and-update in **Lua scripts** so concurrent requests can't race
> - Usable as HTTP middleware or a Go library with per-tenant keys, per-route limits and in-memory fallback if Redis goes down; load-tested with k6 at **42,000+ req/s** on one node with **<1 ms p99** overhead

Interviewers may open the repo, so every claim above has to be true and easy to find.
This file lists what is done, what is missing, and the order to finish it.

## Where it stands (2026-12-02)

| Resume claim | Status | Where |
|---|---|---|
| Token bucket | Done | `main.go` (in-memory), `token_bucket.lua` + `redis.go` (Redis) |
| Atomic check-and-update in Lua | Done for token bucket | `token_bucket.lua`, `TestRedisConcurrentAllow` |
| Per-route limits | Done, **not committed** | `rules.go`, `rules.yaml`, `rules_test.go` |
| Per-tenant keys | Done, **not committed** | `key: header:X-API-Key` in `rules.yaml` |
| Multi-instance setup (3 replicas + nginx + Redis) | Done, partly uncommitted | `docker-compose.yml`, `deploy/nginx.conf` |
| Sliding window | **Missing** | |
| Go library + HTTP middleware | **Missing**: everything is `package main`, handler is inline in `main()` | |
| In-memory fallback when Redis is down | **Missing**: currently returns 503 | `main.go` handler |
| k6 load test, 42k req/s, <1 ms p99 | **Missing**: no script, no numbers | |
| Public repo link on resume | **Missing**: resume still points to the GitHub profile | `resume.tex` TODO |

## Steps, in order

### 0. Commit what exists
The YAML rules work (`rules.go`, `rules.yaml`, `rules_test.go`, `main.go`, `docker-compose.yml`, `go.mod`) is uncommitted.
Commit it first so nothing gets lost.

### 1. Fix: client IP behind nginx (real bug)
With the compose setup, `req.RemoteAddr` is nginx's address, so **every client shares one bucket** for `key: ip` rules.
- nginx: `proxy_set_header X-Real-IP $remote_addr;` and `X-Forwarded-For $proxy_add_x_forwarded_for;`
- `clientIP()`: read `X-Real-IP` / the first `X-Forwarded-For` entry **only when the request comes from a trusted proxy**
  (a `TRUSTED_PROXIES` CIDR list), otherwise use `RemoteAddr`. Trusting the header from anyone lets clients dodge limits.
- Test: two different `X-Real-IP` values from a trusted proxy get separate buckets; the header from an untrusted address is ignored.

This is a good interview story ("found that IP limiting silently broke behind a proxy").

### 2. Split into a library + middleware
Target layout:
```
ratelimit/            importable package
  limiter.go          type Limiter interface { Allow(ctx, key string) (Result, error) }
  memory.go           TokenBucket, in-memory Limiter, Cleanup
  redis.go            Redis token bucket + sliding window
  fallback.go         step 4
  scripts/*.lua       embedded Lua
  rules.go            YAML rules, SelectRule
middleware/
  http.go             func Middleware(rules, limiters, opts) func(http.Handler) http.Handler
cmd/ratelimiter/      the demo server (current main.go, now ~30 lines)
examples/library/     10-line example of using ratelimit directly
```
- Change the module path to `github.com/vivekup3424/ratelimiter` so it is `go get`-able.
- Middleware sets the same `X-RateLimit-*` / `Retry-After` headers as today; add an option for what to do on limiter error (fail open / fail closed).
- README: a "Use as a library" and a "Use as middleware" snippet.

### 3. Sliding window (Redis + Lua)
Add a second algorithm selectable per rule: `algorithm: token_bucket | sliding_window` (default token_bucket).
- Implement the **sliding window counter** (two fixed-window counters, weighted by how far into the current window we are). It is O(1) memory per key.
  Optionally also the **sliding window log** (sorted set, `ZREMRANGEBYSCORE` + `ZCARD` + `ZADD`) and note the memory trade-off in the README.
- All in one Lua script so the read + increment is atomic; use `redis.call("TIME")` like the token bucket so app clocks don't matter.
- Tests: burst at the window boundary (the case fixed windows get wrong), concurrent requests never exceed the limit (same shape as `TestRedisConcurrentAllow`).
- In-memory version too, so the fallback in step 4 supports both algorithms.

### 4. In-memory fallback when Redis is down
Wrap the Redis limiter:
- On a Redis error or timeout (set a short per-call timeout, e.g. 50 ms), use a local in-memory limiter for that key instead of returning 503.
- Circuit breaker: after N consecutive failures, skip Redis for a cooldown, then probe again. Avoids paying the timeout on every request during an outage.
- Document the trade-off: during the outage each replica enforces the limit on its own, so the effective limit is up to `replicas × limit`.
- Expose the state (`X-RateLimit-Backend: redis|local` header, or a log line) so the demo can show it.
- Test with a fake failing limiter, plus a manual demo: `docker compose stop redis`, requests keep working, `start redis`, back to shared limits.

### 5. Load test with k6 and record real numbers
- `bench/k6.js`: constant-arrival-rate scenario against one app instance with Redis, many distinct keys (so it's not all 429s) plus a hot-key case.
- Measure **overhead**, not just throughput: run the same test against the same server with the limiter off (`/healthz` or a flag) and compare p99. That difference is the "<1 ms p99 overhead".
- Also add Go benchmarks (`go test -bench`) for the in-memory and Redis paths.
- Write results to `bench/RESULTS.md`: machine (CPU, cores, RAM), Go and Redis versions, command used, req/s, p50/p95/p99 with and without limiter.
- **If the measured numbers differ from 42,000 req/s / <1 ms, change the resume to the measured numbers.** Never leave an unmeasured number on the resume.
- Likely speedups if needed: Redis pipelining/connection pool size, `EVALSHA` (go-redis `Script.Run` already does this), avoid `fmt` in the hot path.

### 6. Make it look finished
- README rewrite: one-paragraph pitch, architecture diagram (client → nginx → 3 replicas → Redis), algorithm comparison table, fallback behaviour, benchmark table linking `bench/RESULTS.md`, how to run.
- GitHub Actions: `go vet`, `go test -race ./...` with a Redis service container.
- `redis_test.go`: skip cleanly when Redis isn't reachable, so `go test ./...` passes on a laptop without Docker.
- Small fixes: `vals[0].(int64)` in `redis.go` is an unchecked type assertion (return an error instead of panicking); validate `rules.yaml` so a rule with no match is only allowed last.
- Optional, cheap and good for platform roles: Prometheus `/metrics` (allowed/limited counts per rule, Redis latency, fallback active).
- Re-record `demo/demo.gif` showing per-route rules and the Redis-down fallback.

### 7. Publish
- Make the repo public, add a description and topics (`go`, `redis`, `rate-limiting`, `distributed-systems`).
- In `kestrel/resume.tex`, replace the profile link with `https://github.com/vivekup3424/ratelimiter` (remove the TODO) and rebuild `resume.pdf`.

## Interview prep notes
Be ready to explain:
- Token bucket vs sliding window counter vs sliding window log vs fixed window: burst behaviour, memory, accuracy.
- Why Lua: `GET` then `SET` from Go races across replicas; a script runs atomically on Redis.
- Why Redis `TIME` and not the app clock.
- Key expiry: `EXPIRE capacity/rate` means an idle key disappears exactly when it would be full anyway.
- Fail open vs fail closed, and the `replicas × limit` effect during fallback.
- Hot keys and how you'd scale past one Redis (Redis Cluster with hash tags, or local pre-allocation of tokens).
