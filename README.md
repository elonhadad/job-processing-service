# Job Processing Service

A small Go HTTP service for creating, retrieving, and completing jobs. The project is used to practice backend engineering, PostgreSQL, automated testing, Docker, and CI/CD.

## Features

- Create jobs with an ID and a title.
- Retrieve a job by ID.
- Mark a job as `done`.
- Return basic HTTP health status.
- Store jobs in PostgreSQL through a repository interface; an in-memory store is also available for exercises and tests.
- Handle shutdown signals and perform graceful HTTP server shutdown.

## Tech stack

- Go 1.27.3 (as declared in `go.mod`)
- PostgreSQL 16
- `database/sql` with the `pgx` driver
- Ginkgo v2 and Gomega
- Docker and Docker Compose

## Project structure

```text
.
├── main.go                       # Service startup and graceful shutdown
├── http_handler.go               # HTTP routes and handlers
├── job.go                        # Request and job models
├── job_processor.go              # Business logic and repository interface
├── job_store.go                  # In-memory repository
├── postgres_repository.go        # PostgreSQL repository
├── *_test.go                      # Service tests
├── exercises/
│   └── channels/                 # Independent concurrency exercises and tests
├── docker/
│   └── init.sql                  # Initial database schema
├── Dockerfile
├── compose.yaml
├── .env.example
└── go.mod
```

## Quick start with Docker Compose

1. Create a local environment file:

   ```bash
   cp .env.example .env
   ```

2. Edit `.env` and set `POSTGRES_PASSWORD` to a local development password. Use an alphanumeric password for the current connection-string configuration. Never commit `.env`.

3. Validate configuration and start the services:

   ```bash
   docker compose config --quiet
   docker compose up --build -d
   docker compose ps
   ```

4. Check the HTTP endpoint:

   ```bash
   curl -i http://localhost:8080/health
   ```

5. Stop the services (preserving the named database volume):

   ```bash
   docker compose down
   ```

**Existing databases:** Changing `POSTGRES_PASSWORD` in `.env` does not update the password of a previously initialized PostgreSQL database volume. Do not delete volumes to resolve a password mismatch if you need to preserve data.

## API

| Method | Path | Purpose | Success status |
| --- | --- | --- | --- |
| `GET` | `/health` | Basic HTTP health response (`OK`) | `200` |
| `POST` | `/jobs` | Create a job | `201` |
| `GET` | `/jobs/{id}` | Get a job | `200` |
| `PATCH` | `/jobs/{id}` | Set a job status to `done` | `204` |

Create a job:

```bash
curl -i -X POST http://localhost:8080/jobs \
  -H 'Content-Type: application/json' \
  -d '{"id":"job-1","title":"Process a report"}'
```

Retrieve a job:

```bash
curl -i http://localhost:8080/jobs/job-1
```

Complete a job:

```bash
curl -i -X PATCH http://localhost:8080/jobs/job-1 \
  -H 'Content-Type: application/json' \
  -d '{"status":"done"}'
```

The API returns `400` for invalid create/update input, `404` for missing jobs, and `409` for duplicate job IDs. Other unexpected failures may return `500`.

## Tests and checks

```bash
go test ./...
go vet ./...
```

The test suite includes Ginkgo/Gomega tests, including independent channel exercises under `exercises/channels`.

## Configuration

| Variable | Used by | Description |
| --- | --- | --- |
| `POSTGRES_PASSWORD` | Docker Compose | Local PostgreSQL password; set in `.env` |
| `DATABASE_URL` | Go service | PostgreSQL connection string; provided to the app by Compose |

The application starts with a PostgreSQL connection check. `GET /health` currently reports HTTP handler availability rather than performing an end-to-end database readiness check.

## Known limitations and future work

- Job tags are not persisted by the PostgreSQL repository.
- A complete database-backed integration test suite has not been verified.
- The project currently uses a single Go package for the HTTP service; concurrency exercises are separated.
- CI/CD workflows will be introduced using GitHub Actions, with Jenkins studied as a comparable implementation.
- The initial SQL schema creates the `jobs` table; this is not a production schema migration system.

## Repository hygiene

- `.env` is ignored and must never be committed.
- The repository should be checked for secrets and unrelated training history before publishing, even to a private remote.
- The `Dockerfile` and `compose.yaml` are intended for learning and local development.
