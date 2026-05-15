<div align="center">

# URL Shortener

**A fast, minimal URL shortener service written in Go.**

Take long URLs. Turn them into short, shareable codes. Track clicks. Redirect at lightning speed.

[![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![MySQL](https://img.shields.io/badge/MySQL-8.0-4479A1?logo=mysql&logoColor=white)](https://www.mysql.com)
[![Docker](https://img.shields.io/badge/Docker-ready-2496ED?logo=docker&logoColor=white)](https://www.docker.com)
[![License](https://img.shields.io/badge/license-MIT-green)](LICENSE)

</div>

---

## Table of Contents

- [Features](#features)
- [Tech Stack](#tech-stack)
- [Architecture](#architecture)
- [Project Structure](#project-structure)
- [Quick Start](#quick-start)
- [Configuration](#configuration)
- [Database Setup](#database-setup)
- [API Reference](#api-reference)
- [Running with Docker](#running-with-docker)
- [Development](#development)
- [Roadmap](#roadmap)

---

## Features

- **Short URL Creation** — Generate compact, random 6-character codes for any long URL.
- **Fast Redirects** — Single-query lookup, HTTP 301 redirects to the original destination.
- **Click Tracking** — Every redirect increments a click counter; query stats per code.
- **Production-Grade Lifecycle** — Graceful shutdown on `SIGINT`/`SIGTERM`, 5-second drain.
- **Configurable** — YAML config file selectable via CLI flag or environment variable.
- **Containerized** — Multi-stage Dockerfile produces a ~15 MB Alpine-based image.
- **Idiomatic Go** — Standard library `net/http` with the new pattern-routing ServeMux (Go 1.22+).

---

## Tech Stack

| Layer | Technology |
|---|---|
| **Language** | Go 1.25 |
| **HTTP Router** | `net/http` standard library (Go 1.22+ pattern-routing) |
| **Database** | MySQL 8.0 |
| **DB Driver** | [`go-sql-driver/mysql`](https://github.com/go-sql-driver/mysql) |
| **Config** | YAML via [`cleanenv`](https://github.com/ilyakaznacheev/cleanenv) |
| **Logging** | `log/slog` (structured logging, standard library) |
| **Container** | Docker, multi-stage Alpine build |

---

## Architecture

```
                            ┌─────────────────────────┐
                            │       HTTP Client       │
                            │  (curl, browser, app)   │
                            └────────────┬────────────┘
                                         │
                                         ▼
                       ┌────────────────────────────────┐
                       │       net/http ServeMux        │
                       │  POST /shorten                 │
                       │  GET  /{code}                  │
                       │  GET  /stats/{code}            │
                       └────────────┬───────────────────┘
                                    │
                                    ▼
                       ┌────────────────────────────────┐
                       │        URL Handlers            │
                       │   internal/http/handlers/url   │
                       └────────────┬───────────────────┘
                                    │
                                    ▼
                       ┌────────────────────────────────┐
                       │     Storage Interface          │
                       │   internal/storage             │
                       │  (decouples DB from handlers)  │
                       └────────────┬───────────────────┘
                                    │
                                    ▼
                       ┌────────────────────────────────┐
                       │     MySQL Implementation       │
                       │   internal/storage/mysql       │
                       └────────────┬───────────────────┘
                                    │
                                    ▼
                       ┌────────────────────────────────┐
                       │         MySQL 8.0              │
                       │       (urls table)             │
                       └────────────────────────────────┘
```

The codebase follows a **clean dependency direction**: handlers depend on a `Storage` interface, not the concrete MySQL type. Swapping in a different backend (Postgres, Redis, in-memory) requires implementing the interface — no handler changes.

---

## Project Structure

```
url-shortener/
├── cmd/
│   └── url-shortener/
│       └── main.go                # Entry point — wires everything together
│
├── config/
│   └── local.yaml                 # Default local config
│
├── internal/
│   ├── config/
│   │   └── config.go              # Config struct + MustLoad()
│   │
│   ├── http/
│   │   └── handlers/
│   │       └── url/
│   │           └── url.go         # Shorten, Redirect, Stats handlers
│   │
│   ├── storage/
│   │   ├── storage.go             # URL struct + Storage interface
│   │   └── mysql/
│   │       └── mysql.go           # MySQL implementation
│   │
│   └── utils/
│       └── shortcode/
│           └── shortcode.go       # Random short-code generator
│
├── Dockerfile                     # Multi-stage Alpine build
├── .dockerignore                  # Build-context filter
├── go.mod
├── go.sum
└── README.md
```

---

## Quick Start

### Prerequisites

- **Go 1.25+** ([download](https://go.dev/dl/))
- **MySQL 8.0** running locally on `localhost:3306`
- A database named `url_shortener` with the `urls` table (see [Database Setup](#database-setup))

### One-minute setup

```bash
# 1. Clone the repo
git clone https://github.com/yashlt224/url-shortener.git
cd url-shortener

# 2. Install dependencies
go mod download

# 3. Set up the database (one-time)
mysql -uroot -p < scripts/init.sql      # or run the CREATE TABLE manually

# 4. Run the server
go run cmd/url-shortener/main.go --config=config/local.yaml
```

You'll see:

```
2026/05/15 17:42:01 INFO connected to mysql successfully
2026/05/15 17:42:01 INFO server started address=:8080
```

The server is now listening at **`http://localhost:8080`**.

---

## Configuration

Configuration lives in [`config/local.yaml`](config/local.yaml):

```yaml
env: "local"

db:
  host: "localhost"
  port: 3306
  user: "root"
  password: "root"
  name: "url_shortener"

http_server:
  address: ":8080"
```

### Two ways to point at a config file

The application resolves its config in this order:

1. **`CONFIG_PATH` environment variable** (if set)
2. **`--config` CLI flag** (defaults to `config/local.yaml`)

```bash
# Via CLI flag (preferred for local dev)
go run cmd/url-shortener/main.go --config=config/local.yaml

# Via environment variable (preferred for containers / CI)
CONFIG_PATH=config/local.yaml go run cmd/url-shortener/main.go
```

### Required fields

| Field | Type | Description |
|---|---|---|
| `env` | string | Environment name (`local`, `dev`, `prod`) — used for logging |
| `db.host` | string | MySQL hostname |
| `db.port` | int | MySQL TCP port |
| `db.user` | string | MySQL username |
| `db.password` | string | MySQL password (can be empty) |
| `db.name` | string | Database name |
| `http_server.address` | string | Listen address, e.g. `:8080` or `0.0.0.0:80` |

The app uses [`cleanenv`](https://github.com/ilyakaznacheev/cleanenv) under the hood — fields marked `env-required` will fail loudly at startup if missing.

---

## Database Setup

The service expects a single table:

```sql
CREATE DATABASE IF NOT EXISTS url_shortener;
USE url_shortener;

CREATE TABLE IF NOT EXISTS urls (
    id            BIGINT       AUTO_INCREMENT PRIMARY KEY,
    short_code    VARCHAR(10)  NOT NULL UNIQUE,
    original_url  TEXT         NOT NULL,
    click_count   INT          NOT NULL DEFAULT 0,
    created_at    TIMESTAMP    DEFAULT CURRENT_TIMESTAMP
);
```

### Schema overview

| Column | Type | Purpose |
|---|---|---|
| `id` | `BIGINT` (auto-increment) | Internal primary key |
| `short_code` | `VARCHAR(10)` UNIQUE | The 6-char short code returned to clients |
| `original_url` | `TEXT` | The original (long) URL |
| `click_count` | `INT` | Number of times this short code has been resolved |
| `created_at` | `TIMESTAMP` | Auto-set on insert |

---

## API Reference

The service exposes three endpoints:

| Method | Path             | Description                            |
|--------|------------------|----------------------------------------|
| `POST` | `/shorten`       | Create a short URL                     |
| `GET`  | `/{code}`        | Redirect to the original URL           |
| `GET`  | `/stats/{code}`  | Get usage statistics for a short code  |

---

### `POST /shorten` — Create a short URL

**Request**

```http
POST /shorten HTTP/1.1
Host: localhost:8080
Content-Type: application/json

{
  "url": "https://www.example.com/some/long/path?with=query"
}
```

**Response — 200 OK**

```json
{
  "short_code": "aB3kPq"
}
```

**Possible error responses**

| Status | Body | When |
|---|---|---|
| `400` | `{"error":"invalid request body"}` | JSON malformed |
| `400` | `{"error":"url is required"}` | `url` field missing or empty |
| `500` | `{"error":"failed to create short URL"}` | DB write failed (check server logs) |

**Example with `curl`**

```bash
curl -X POST http://localhost:8080/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://www.example.com"}'
```

---

### `GET /{code}` — Redirect

Looks up the original URL for the given code and issues an HTTP 301 redirect. Each successful resolution increments the click counter.

**Request**

```http
GET /aB3kPq HTTP/1.1
Host: localhost:8080
```

**Response — 301 Moved Permanently**

```http
HTTP/1.1 301 Moved Permanently
Location: https://www.example.com
```

**Error**

| Status | Body | When |
|---|---|---|
| `404` | `{"error":"short url not found"}` | Code does not exist in the DB |

**Example**

```bash
curl -v http://localhost:8080/aB3kPq
```

In a browser, just visit `http://localhost:8080/aB3kPq` — you'll be redirected.

---

### `GET /stats/{code}` — Stats

Returns a JSON payload with usage statistics for a short code.

**Request**

```http
GET /stats/aB3kPq HTTP/1.1
Host: localhost:8080
```

**Response — 200 OK**

```json
{
  "short_code": "aB3kPq",
  "original_url": "https://www.example.com",
  "click_count": 17,
  "created_at": "2026-05-15T17:42:33Z"
}
```

**Error**

| Status | Body | When |
|---|---|---|
| `404` | `{"error":"short url not found"}` | Code does not exist |

**Example**

```bash
curl http://localhost:8080/stats/aB3kPq
```

---

## Running with Docker

A multi-stage [`Dockerfile`](Dockerfile) is included. The final image is **~15 MB** (Alpine + the Go binary).

### Build the image

```bash
docker build -t url-shortener .
```

### Run the container

```bash
docker run -d \
  --name url-shortener \
  -p 8080:8080 \
  -e CONFIG_PATH=/app/config/local.yaml \
  url-shortener
```

> **Heads-up:** if your MySQL is running on your host (not in a container), use `host.docker.internal` instead of `localhost` for `db.host` in your config — `localhost` inside a container refers to the container itself, not your Mac.

### Multi-container setup (Docker Compose)

A `docker-compose.yml` setup runs MySQL and the app together with one command:

```bash
docker compose up
```

The Compose stack:

- Spins up MySQL with a persistent named volume so data survives restarts.
- Auto-creates the schema via `init.sql` on first boot.
- Starts the app only after MySQL passes a health check.
- Exposes the service at `http://localhost:8080`.

To tear it down:

```bash
docker compose down        # stop, keep data
docker compose down -v     # stop and wipe DB data (clean slate)
```

---

## Development

### Run locally

```bash
go run cmd/url-shortener/main.go --config=config/local.yaml
```

### Build a binary

```bash
go build -o bin/url-shortener ./cmd/url-shortener
./bin/url-shortener --config=config/local.yaml
```

### Format and vet

```bash
go fmt ./...
go vet ./...
```

### Graceful shutdown

The server listens for `SIGINT` and `SIGTERM`. When triggered (e.g., `Ctrl+C` or `docker stop`):

1. The HTTP listener stops accepting new connections.
2. In-flight requests have **up to 5 seconds** to complete.
3. After the deadline, the process exits cleanly.

This makes the service safe to run in any orchestrator (Docker, Kubernetes, systemd).

---

## Roadmap

Future improvements being considered:

- [ ] Custom short codes (user-chosen aliases)
- [ ] URL expiration (`expires_at` column + cleanup job)
- [ ] Per-code analytics (timestamps, geo, referrer)
- [ ] Rate limiting on `/shorten`
- [ ] Authentication for management endpoints
- [ ] Postgres storage adapter (interface already supports it)
- [ ] Distributed-safe short-code generation (current generator uses random; collisions theoretically possible at scale)
- [ ] OpenAPI / Swagger spec
- [ ] Prometheus metrics endpoint
- [ ] CI workflow (GitHub Actions) — lint, test, build, publish image

---

## License

Released under the [MIT License](LICENSE).

---

<div align="center">

**Built with Go.**

If you find this useful, consider giving the repo a star.

</div>
