# consentd

A small Go service that answers one question: **may we use this user's data of this category for this purpose, and why?**
Inspired by how consent and privacy platforms make data-use decisions. Every answer includes a decision trace showing which rules applied.

## Run it

```bash
go test ./...
go run ./cmd/server            # listens on :8080

curl -s -XPOST localhost:8080/v1/decide -d \
  '{"user_id":"u1","region":"EU","data_category":"email","purpose":"advertising"}'
# denied: no consent on record

curl -s -XPUT localhost:8080/v1/consent -d \
  '{"user_id":"u1","purpose":"advertising","granted":true}'
# decide again: now allowed
```

## How decisions work
1. Find every rule whose region, data category, and purpose match (`*` matches anything).
2. The highest-priority match wins. On a tie, **deny wins**.
3. `allow` and `deny` decide immediately. `require_consent` checks the user's recorded consent.
4. No matching rule means **default deny**.

## Layout
- `internal/engine`: pure decision logic (no HTTP or DB), table-driven tests, benchmark
- `internal/store`: `Store` interface and in-memory implementation
- `internal/api`: HTTP handlers (`POST /v1/decide`, `PUT /v1/consent`, `GET /healthz`) and `httptest` tests
- `db/schema.sql`: Postgres schema for policies, consents, and a decision log

## Results (fill in with your own measurements)
- `BenchmarkDecide`: ~660 ns/op, 5 allocs/op (5 rules, one machine)
- Load test (`hey` or `k6`): _req/s and p95 latency: TODO_

## Roadmap
- [ ] Postgres `Store` implementation (using `db/schema.sql`)
- [ ] Persist every decision with its trace to the `decisions` table
- [ ] React + TypeScript page showing a decision and its reasoning
- [ ] Rate-limit middleware (reuse your Python rate limiter's algorithm in Go)
- [ ] Load test and a short write-up of what you found
