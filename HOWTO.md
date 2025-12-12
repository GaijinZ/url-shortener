# HOWTO — Run database and applications

This document explains how to run the Redis database, the API service and the CLI for this project. It includes both Docker Compose (recommended) and local development instructions (PowerShell examples).

Prerequisites
- Go (1.20+ recommended)
- Docker & Docker Compose (if using containers)
- Git (optional)

Quick (recommended): run everything with Docker Compose

From the repository root run:

```powershell
docker-compose up --build
```

That will build `api` and `cli` images and start `redis` and `api`. The `cli` service has an entrypoint and depends on `api`.

Run in background:

```powershell
docker-compose up -d --build
```

Stop and remove the services:

```powershell
docker-compose down
```

Run Redis only (Docker)

If you want to run only Redis via Docker:

```powershell
docker run -d --name url_shortener_redis -p 6379:6379 redis:7.0-alpine
```

Local development (run API and CLI locally, use Docker Redis)

1. Start Redis (see above) or run a remote Redis and note host/port.
2. Set required environment variables in PowerShell (example):

```powershell
$env:REDIS_HOST = "localhost"
$env:REDIS_PORT = "6379"
$env:SHORT_URL_MAX_LEN = "10"
$env:API_HOST = "0.0.0.0"
$env:API_PORT = "9000"
```

3. Run the API from the repository root:

```powershell
go run ./cmd/api
```

By default the API listens on `$env:API_HOST:$env:API_PORT`.

4. Run the CLI (it expects `API_BASE`):

```powershell
$env:API_BASE = "http://localhost:9000"
go run ./cmd/cli
```

CLI usage examples

The CLI executable in `cmd/cli/main.go` accepts commands: `add`, `check`, `update`, `delete`.
Make sure `API_BASE` points at a running API (e.g. `http://localhost:9000`). Examples below use PowerShell.

Run the CLI inside Docker (via Compose):

```powershell
# Add a new URL and print the short code
docker-compose run --rm cli add "https://example.com"

# Check a short URL (prints original or HTML preview when using leading '!')
docker-compose run --rm cli check abc123
docker-compose run --rm cli check !abc123  # preview

# Update a short identifier to point to a different original URL
docker-compose run --rm cli update abc123 "https://example.com/new"

# Delete a short URL
docker-compose run --rm cli delete abc123
```

Run with `go run`:

```powershell
# Add a new URL and print the short code
go run ./cmd/cli add "https://example.com"

# Check a short URL (prints original or HTML preview when using leading '!')
go run ./cmd/cli check abc123
go run ./cmd/cli check "!abc123"   # preview

# Update a short identifier to point to a different original URL
go run ./cmd/cli update abc123 "https://example.com/new"

# Delete a short URL
go run ./cmd/cli delete abc123
```

Run the built binary (after `go build`):

```powershell
.\bin\cli add "https://example.com"
.\bin\cli check abc123
```

Building binaries

```powershell
go build -o bin/api ./cmd/api
go build -o bin/cli ./cmd/cli

# then run
.\bin\api
.\bin\cli
```

Running tests

Run all tests:

```powershell
go test ./... -v
```

Run package-specific tests:

```powershell
go test ./utils -v
go test ./internal/api/handler -v
go test ./internal/api/repository -v
```

Notes and troubleshooting
- If `SHORT_URL_MAX_LEN` is missing or not an integer the API will return an error when generating URLs; set it via environment or use Docker Compose which sets it in the `api` service.
- If the API cannot connect to Redis, check `REDIS_HOST`/`REDIS_PORT` and that Redis is running and reachable.
- On Windows running Docker containers that need to reach services on the host may require `host.docker.internal` instead of `localhost` for `REDIS_HOST` when running containers that call back to the host.
- To inspect logs:

```powershell
docker-compose logs -f api
docker-compose logs -f redis
```

Cleaning up (remove containers/images):

```powershell
docker-compose down --rmi local --volumes
docker rm -f url_shortener_redis  # if you ran redis manually
```

If you'd like, I can also add a small `Makefile` or `task` scripts to simplify these commands. Would you like that? 
