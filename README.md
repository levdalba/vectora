# Vectora

Vectora is an API-first model routing engine for coding tasks.

It stores public benchmark data, derives task-specific performance scores, and recommends the best model by `quality`, `cost`, or `balanced` priority.

## Current Scope

- Seed model metadata (provider, pricing, context window)
- Seed coding benchmark scores
- Ingest benchmark snapshots from JSON file/URL
- Compute derived task performance by category
- Store runtime execution feedback events
- Blend benchmark priors with runtime feedback in routing
- Route model recommendations from CLI or HTTP API

## Tech Stack

- Go
- SQLite (via `modernc.org/sqlite`)

## Project Structure

```
cmd/vectora/            # CLI entrypoint
internal/api/           # HTTP server and handlers
internal/benchmark/     # model + benchmark types and seed data
internal/db/            # SQLite store and migrations
internal/router/        # scoring and routing logic
```

## Quick Start

### 1) Build

```bash
go build -o vectora ./cmd/vectora
```

### 2) Seed a local DB

By default, Vectora uses `~/.vectora/vectora.db`.  
If needed, override with `VECTORA_DB`.

```bash
VECTORA_DB=./data/vectora.db ./vectora seed
```

### 3) Ingest external snapshot data

```bash
VECTORA_DB=./data/vectora.db ./vectora ingest -input ./data/snapshot.example.json
VECTORA_DB=./data/vectora.db ./vectora ingest -input https://your-domain.com/vectora-snapshot.json -replace
```

### 4) CLI usage

```bash
./vectora models
./vectora scores claude-opus-4-6
./vectora compare algorithmic
./vectora route algorithmic -priority quality
./vectora route algorithmic -priority cost
./vectora route -json debugging
./vectora ingest -input ./data/snapshot.example.json
./vectora feedback -task debugging -model qwen-3.5 -quality 90 -success=true -latency-ms 2300 -input-tokens 1200 -output-tokens 300 -cost-usd 0.031
./vectora stats debugging
```

Task categories:

- `algorithmic`
- `api_crud`
- `refactor`
- `debugging`
- `security`
- `frontend`
- `data_processing`
- `system`
- `testing`

Priorities:

- `quality`
- `cost`
- `balanced`

## Run HTTP API

```bash
VECTORA_DB=./data/vectora.db ./vectora serve -addr :8080
```

### Endpoints

- `GET /healthz`
- `GET /v1/task-categories`
- `GET /v1/models`
- `GET /v1/models/{id}/scores`
- `GET /v1/compare/{task_category}`
- `GET /v1/route?task_category=debugging&priority=balanced`
- `POST /v1/route`
- `POST /v1/feedback`
- `GET /v1/feedback/stats?task_category=debugging`

Example route request:

```bash
curl -s -X POST http://127.0.0.1:8080/v1/route \
  -H "Content-Type: application/json" \
  -d '{"task_category":"api_crud","priority":"cost"}'
```

Example feedback event:

```bash
curl -s -X POST http://127.0.0.1:8080/v1/feedback \
  -H "Content-Type: application/json" \
  -d '{"task_category":"debugging","model_id":"qwen-3.5","quality_score":92,"success":true,"latency_ms":2400,"input_tokens":1400,"output_tokens":350,"total_cost_usd":0.028}'
```

## Tests

```bash
go test ./...
```

## Notes

- Seed data is a static snapshot of public benchmarks and prices from March 2026, so it is out of date. Use `ingest` to load newer numbers.
- `ingest` accepts the schema shown in [`data/snapshot.example.json`](data/snapshot.example.json).
- Routing quality improves as benchmark coverage and real execution feedback increase.
