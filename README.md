# ratelimiter

A token bucket rate limiter in Go, built step by step to learn how rate limiting works. It runs as a small HTTP server that limits clients using rules from a YAML file, and can share its buckets across several copies of the server through Redis.

![demo](demo/demo.gif)

## How it works

Each client gets a bucket of tokens. Every request takes one token. If the bucket is empty, the request is rejected with `429 Too Many Requests`. Tokens refill continuously, so a client can send a burst up to the bucket size, then keep going at the refill rate.

Which bucket a request uses is decided by [rules](#rules). Each rule has its own buckets, kept separate from other rules' buckets, and gives each client its own bucket, picked by IP address or by a header.

Buckets live in one of two places:

- **In memory**, when `REDIS_ADDR` is not set. Each copy of the server has its own buckets. Buckets of clients who have gone quiet long enough to refill completely are removed once a minute.
- **In Redis**, when `REDIS_ADDR` is set. All copies share the same buckets. Taking a token runs as one Lua script (`token_bucket.lua`), so two copies can't both take the last token. If Redis can't be reached, the server answers `503`.

## Rules

Rules are read from the file named by `RULES_FILE`. Without it, the server uses a single default rule: a bucket of 5 tokens per IP, refilling at 1 per second.

```yaml
rules:
  - name: login
    match:
      path: /login
      method: POST
    key: ip
    limit: 5
    per: 1m

  - name: api
    match:
      path_prefix: /api/
    key: header:X-API-Key
    limit: 100
    per: 1m
    burst: 20

  - name: default
    key: ip
    limit: 60
    per: 1m
```

| Field | Meaning |
|---|---|
| `name` | Required and unique. Shown in the `X-RateLimit-Rule` header. |
| `match.path` | Only requests to exactly this path. |
| `match.path_prefix` | Only requests whose path starts with this. Can't be combined with `match.path`. |
| `match.method` | Only requests with this method, such as `POST`. |
| `key` | Gives each client its own bucket: `ip`, or `header:<Name>` to use that header's value. |
| `limit` / `per` | Refill rate: `limit` tokens every `per` (a duration such as `1s`, `1m`, `1h`). |
| `burst` | Bucket size. Defaults to `limit`. |

A rule with no `match` matches every request. Rules are checked from top to bottom, and the first one that matches **and** can find its key is used. If a request has no `X-API-Key` header, for example, the `api` rule above is skipped and the next one that matches is used. If no rule applies, the request is allowed without any limit.

Unknown fields and invalid values stop the server at startup with an error naming the rule.

## Run

On your machine, with in-memory buckets:

```
go run .
```

With your own rules:

```
RULES_FILE=rules.yaml go run .
```

With Docker Compose (3 copies of the server behind nginx, sharing buckets in Redis, using `rules.yaml`):

```
docker compose up --build
```

Then, in another terminal:

```
curl -i localhost:8080
```

## Environment variables

| Variable | Meaning |
|---|---|
| `RULES_FILE` | Path to the rules file. Without it, the built-in default rule is used. |
| `REDIS_ADDR` | Redis address, such as `localhost:6379`. Without it, buckets are kept in memory. |

## Response headers

| Header | Meaning |
|---|---|
| `X-RateLimit-Rule` | Name of the rule that was applied |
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
