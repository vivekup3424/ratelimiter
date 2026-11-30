# ratelimiter

A token bucket rate limiter in Go, built step by step to learn how rate limiting works. It runs as a small HTTP server that limits each client by IP address.

![demo](demo/demo.gif)

## How it works

Each client gets a bucket that holds up to **5 tokens** and refills at **1 token per second**.

- Every request takes one token.
- If the bucket is empty, the request is rejected with `429 Too Many Requests`.
- Tokens refill continuously, so a client can burst up to 5 requests, then make 1 per second after that.
- Buckets of clients who have gone quiet long enough to refill completely are removed once a minute, so memory doesn't grow forever.

## Run

```
go run .
```

Then, in another terminal:

```
curl -i localhost:8080
```

## Response headers

| Header | Meaning |
|---|---|
| `X-RateLimit-Limit` | Bucket size: the most requests allowed in a burst |
| `X-RateLimit-Remaining` | Requests the client can still make right now |
| `X-RateLimit-Reset` | Seconds until the bucket is full again |
| `Retry-After` | Only on `429`: seconds until the next request will be allowed |

## Test

```
go test -race ./...
```

## Re-record the demo

The GIF is generated with [vhs](https://github.com/charmbracelet/vhs) from `demo/demo.tape`:

```
vhs demo/demo.tape
```
