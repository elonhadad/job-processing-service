# Job Processing Service

A small Go HTTP service for creating, retrieving, and completing jobs. The project is used to practice backend engineering, PostgreSQL, automated testing, Docker, and CI/CD.

## Features

- Create jobs with an ID and a title.
- Retrieve a job by ID.
- Mark a job as `done`.
- Return basic HTTP health status.
- Check database readiness separately at `/readyz`.
- Store jobs in PostgreSQL through a repository interface; an in-memory store is also available for exercises and tests.
- Handle shutdown signals and perform graceful HTTP server shutdown.
- Configure the listen address and shutdown timeout through environment variables.
- Provide tested worker-pool and repository lease primitives for future runtime integration.
- Describe deployments with Kubernetes manifests and a configurable Helm chart.

## Tech stack

- Go 1.27.3 (as declared in `go.mod`)
- PostgreSQL 16 in Compose; PostgreSQL 17 in the Kubernetes database manifest
- `database/sql` with the `pgx` driver
- Ginkgo v2 and Gomega
- Docker and Docker Compose

## Project structure

```text
.
├── cmd/job-service/              # main.go: composition root and graceful shutdown
├── internal/
│   ├── config/                   # Environment values and duration defaults
│   ├── domain/                   # Job, status constants, and shared errors
│   ├── service/                  # JobProcessor and its JobRepository interface
│   ├── repository/
│   │   ├── memory/               # Mutex-protected store and private lease state
│   │   └── postgres/             # SQL repository and integration tests
│   ├── transport/http/           # Routing, request DTOs, health and readiness
│   └── worker/                   # Context-aware worker pool; not wired at startup
├── exercises/channels/           # Independent concurrency exercises and tests
├── docker/                       # Initial schema and existing SQL migrations
├── k8s/                          # Kubernetes manifests
├── helm/job-service/             # Helm chart, preview values, and smoke test
├── tmp/                          # Kubernetes scheduling exercises
├── .github/workflows/            # Manually triggered GitHub Actions exercises
├── Dockerfile
├── compose.yaml
├── .env.example
└── go.mod
```

Tests live alongside their implementation, with a Ginkgo suite entry point in each test package.

## Architecture

`cmd/job-service/main.go` owns database setup, dependency injection, HTTP server configuration, signals, and shutdown. It injects `postgres.New(db)` into `service.NewJobProcessor`, then passes the processor and database pinger to `httptransport.NewRouter`. The service owns the existing repository interface; both repositories satisfy it implicitly. This keeps business logic independent of storage and allows tests to inject the memory store or a fake.

The diagram shows production imports. The worker package has its own `JobRunner` interface and no application-package imports. It remains disconnected from the composition root.

```mermaid
flowchart TD
    main[cmd/job-service] --> config[internal/config]
    main --> http[internal/transport/http]
    main --> service[internal/service]
    main --> postgres[internal/repository/postgres]
    http --> service
    http --> domain[internal/domain]
    service --> domain
    postgres --> domain
    memory[internal/repository/memory] --> domain
    worker[internal/worker: JobRunner interface]
```

`domain` contains the shared job representation, statuses, and errors. HTTP request DTOs remain private to the transport package; in-memory claim tokens and lease timestamps remain private to the memory repository. `internal` prevents other modules from importing application internals. No common utility package or dependency injection framework is needed.

Runtime processing remains synchronous: `PATCH /jobs/{id}` calls `JobProcessor.Process`, which uses `Find` and `Complete`. Atomic claiming, leases, and ownership-aware completion exist in the repositories and their interface, but the processor does not use them. The worker pool is not connected to the HTTP runtime; retries and asynchronous dispatch remain unimplemented.

### Worker and lease primitives

`worker.RunPool` consumes job IDs from a caller-provided channel, runs a configurable number of workers, and cancels the pool when a worker fails. A closed input channel ends processing; context cancellation is propagated to the runner. The pool does not create a queue or dispatch HTTP requests.

Both repositories expose `Claim` and `CompleteClaim`. A pending job or a processing job with an expired lease can be claimed; an active lease prevents another claim. Completion requires the current claim token and an unexpired lease, then clears the ownership fields. PostgreSQL enforces claims through an atomic conditional update; the memory store protects the same operations with a mutex. The integration tests exercise concurrent claims and reject completion by an expired or replaced owner.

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

## Run Go locally

With `DATABASE_URL` pointing to a local PostgreSQL database initialized with `docker/init.sql`:

```bash
go run ./cmd/job-service
# Or build the executable explicitly:
go build -o job-service ./cmd/job-service
./job-service
```

The Docker build uses the same command package and still installs the executable at `/app/job-service`. Compose builds from the repository root. Kubernetes and Helm keep the same executable path, environment variables, ports, and probes.

## Kubernetes and Helm learning setup

The manifests and chart configure rolling updates (`maxSurge: 1`, `maxUnavailable: 0`), readiness and liveness probes, resource requests and limits, and a dedicated service account with automatic API-token mounting disabled. Shutdown settings coordinate a five-second pre-stop delay, a twenty-second application shutdown timeout, and a forty-five-second pod termination grace period.

The chart references an existing database secret, supports preview overrides, validates replica and service-port values with `values.schema.json`, and includes a Helm test hook that requests `/readyz`. The database and its secret must be prepared separately. Default image tags identify an earlier learning build; supply the image tag built for your local environment when rendering or using the chart.

Render both configurations locally without contacting a cluster:

```bash
helm template job-service helm/job-service --namespace job-service
helm template job-service helm/job-service --namespace job-service \
  -f helm/job-service/values-preview.yaml
```

The `tmp/` manifests preserve the independent node-affinity, pod-affinity, topology-spread, resource, and worker-placement exercises.

## API

| Method | Path | Purpose | Success status |
| --- | --- | --- | --- |
| `GET` | `/health` | Basic HTTP health response (`OK`) | `200` |
| `GET` | `/readyz` | Database readiness check | `200` (`503` when unavailable) |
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
gofmt -l cmd internal exercises
go build ./...
go test -count=1 ./...
go test -race -count=1 ./...
go vet ./...
go test -count=1 -coverpkg=./... -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
docker build -t job-processing-service:dev .
helm lint helm/job-service
helm lint helm/job-service -f helm/job-service/values-preview.yaml
```

The test suite includes Ginkgo/Gomega tests, including independent channel exercises under `exercises/channels`. `-coverpkg=./...` includes coverage contributed by tests in other packages, keeping total coverage comparable across package moves. The shutdown test needs a local loopback listener.

The two PostgreSQL integration tests skip when `TEST_DATABASE_URL` is unset. To run them, create a disposable local database and export its connection string, then initialize it and run the suite:

```bash
# TEST_DATABASE_URL must refer to your disposable local test database.
psql "$TEST_DATABASE_URL" -v ON_ERROR_STOP=1 -f docker/init.sql
go test -count=1 ./...
go test -race -count=1 ./...
```

These tests cover concurrent claiming, expired leases, and ownership-aware completion. They insert test rows, so discard the disposable database afterward. Fresh databases use `docker/init.sql`; the existing files under `docker/migrations` are for older schemas and should not be reapplied to a fresh schema.

The existing CI workflows are manually triggered learning exercises and do not run Go checks automatically. Helm lint and template rendering are local checks; the chart's deployment smoke test requires a separately managed local cluster.

## Configuration

| Variable | Used by | Description |
| --- | --- | --- |
| `POSTGRES_PASSWORD` | Docker Compose | Local PostgreSQL password; set in `.env` |
| `DATABASE_URL` | Go service | PostgreSQL connection string; provided to the app by Compose |
| `HTTP_ADDR` | Go service | HTTP listen address; defaults to `:8080` |
| `SHUTDOWN_TIMEOUT` | Go service | Positive shutdown duration; defaults to `10s` for missing or invalid values |
| `TEST_DATABASE_URL` | Integration tests | Disposable local PostgreSQL connection string; unset to skip |

The application starts with a PostgreSQL connection check. `GET /health` reports HTTP handler availability; `GET /readyz` pings the database with a one-second timeout.

## Known limitations and future work

- Job tags are not persisted by the PostgreSQL repository.
- PostgreSQL integration coverage is limited to claiming and lease ownership; it is not a complete database-backed test suite.
- Worker dispatch, processor ownership integration, retries, and metrics remain future work.
- Automated Go validation is not yet connected to the existing GitHub Actions exercises.
- The initial SQL schema creates the `jobs` table; this is not a production schema migration system.

## Repository hygiene

- `.env` is ignored and must never be committed.
- The repository should be checked for secrets and unrelated training history before publishing, even to a private remote.
- The `Dockerfile` and `compose.yaml` are intended for learning and local development.
