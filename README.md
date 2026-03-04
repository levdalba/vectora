# Vectora

Vectora is an API-first model routing engine for coding tasks.

It stores public benchmark data, derives task-specific performance scores, and recommends the best model by `quality`, `cost`, or `balanced` priority.

## Current Scope

- Seed model metadata (provider, pricing, context window)
- Seed coding benchmark scores
- Compute derived task performance by category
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

### 3) CLI usage

```bash
./vectora models
./vectora scores claude-opus-4-6
./vectora compare algorithmic
./vectora route algorithmic -priority quality
./vectora route algorithmic -priority cost
./vectora route -json debugging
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

Example route request:

```bash
curl -s -X POST http://127.0.0.1:8080/v1/route \
  -H "Content-Type: application/json" \
  -d '{"task_category":"api_crud","priority":"cost"}'
```

## Tests

```bash
go test ./...
```

## Notes

- Current seed data is static and sourced from public benchmark/pricing snapshots.
- Routing quality improves as benchmark coverage and real execution feedback increase.
