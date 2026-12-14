# AGENTS

**Entry points**
- Server API: `cmd/book-service/main.go`
- Seeds loader: `cmd/seeds/main.go`

**Common make commands** (always prefer these to raw `go`/`docker` commands)
- `make go`: runs the server (fmt + vet + `go run`)
- `make test`: fmt, vet, then runs unit tests for `./internal/...` and `./cmd/...` with coverage summary
- `make lint`: lints only files changed in the current PR (`golangci-lint -n`)
- `make lint-all`: full lint of all `cmd` and `internal` packages
- `make format`: runs `go fmt ./...`
- `make up`: creates Docker network `book_service` and starts the service stack via `docker-compose.yml`
- `make down`: stops the stack and removes the network
- `make restart`: `down` then `up`
- `make migrate`: applies all pending migrations (requires the Docker network to exist)
- `make migrate_create name=YOUR_NAME`: scaffolds a new migration file in `migrations/`
- `make migrate_up_1` / `make migrate_down_1`: apply or revert a single migration step
- `make load_seeds`: loads `seeds/*.sql` (the canonical set of 10 books)
- `make client`: regenerates the Go client from `doc/swagger.yml` (oapi-codegen) into `gen/book_client.gen.go`
- `make up-integration-tests-environment`: brings up the isolated test stack (`docker-compose.test.yml`)
- `make run-integration-tests`: waits for the server, then runs `go test ./integration-tests/...` in the `tester` container
- `make down-integration-tests-environment`: tears down the test stack

**Running a single test**
- Use the standard go syntax, e.g. `go test ./internal/adapters/controller -run TestBooksController` (or any package path)

**Environment variables** (must be set for local Docker runs; examples in `configs/.env.example`)
- `BOOK_SERVICE_DEV_MODE`: `true|false`
- `BOOK_SERVICE_LOG_LEVEL`: any `logrus` level (debug, info, warn, error)
- `BOOK_SERVICE_TIMEZONE`: IANA timezone (default `Asia/Vladivostok`)
- `BOOK_SERVICE_HTTP_IP` / `BOOK_SERVICE_HTTP_PORT` / `BOOK_SERVICE_HTTP_READ_TIMEOUT` / `BOOK_SERVICE_HTTP_WRITE_TIMEOUT`
- Database: `BOOK_SERVICE_DB_HOST`, `*_PORT`, `*_USER`, `*_PASSWORD`, `*_NAME`, `*_CHARSET`, `*_MAX_OPEN_CONNECTIONS`, `*_MAX_IDLE_CONNECTIONS`, `*_CONN_MAX_LIFETIME`
- CORS: `BOOK_SERVICE_CORS_ORIGIN`, `*_MAX_AGE`, `*_METHODS`, `*_HEADERS`, `*_CREDENTIALS`

**Docker specifics**
- Local sandbox: `deployments/docker-compose.yml`, with `http` (dev.Dockerfile, air + dlv, ports `8085:8080`, `2345-2346`) and `db` (Percona 8.0.19).
- The local network name is **book_service**; migration commands rely on this network to reach the MySQL container.
- The prod entrypoint (`build/docker-entrypoint.sh`) first waits for the DB port (up to 60s), so the container does not crash if the DB starts later.
- Migrations run automatically on container start when `BOOK_SERVICE_DEV_MODE != false`: dev container via `build/dev-entrypoint.sh` (before `air`), prod/test image via `build/docker-entrypoint.sh` (before the app binary). Integration tests apply the schema themselves with the `migrate` binary (installed in the tester image and in the CI job); do not rely on the entrypoint migrations in CI.
- Integration-test stack uses a separate compose file (`deployments/docker-compose.test.yml`) with `http` (prod image) + `db` + `tester` (Delve on `:2345`).

**CI pipeline shortcuts** (mirrored in `.github/workflows/ci.yml`)
- Unit tests: `go test -v -race ./internal/... ./cmd/...`
- Style check: `test -z "$(gofmt -d -l ./cmd/ ./internal/ | tee /dev/stderr)"`
- Lint for PR: `golangci-lint run -c .golangci.yml --new-from-rev <merge-base with the PR base branch> ./cmd/... ./internal/...`
- Full lint for master: `golangci-lint run -c .golangci.yml ./cmd/... ./internal/...`
- Build image: buildx build of `build/Dockerfile` (manual `build` job via `workflow_dispatch`, push to GHCR: `ghcr.io/<owner>/<repo>:<sha>` + `latest`)
- Integration test job starts percona (service `db`) + the built image (service `http`), exposes `127.0.0.1:3306`/`127.0.0.1:8080` to the runner, installs `migrate` and runs `go test -count=1 -v ./integration-tests/...` with `INTEGRATION_TESTS_SERVER_URL=http://127.0.0.1:8080` and `INTEGRATION_TESTS_DB_HOST=127.0.0.1` (defaults inside the test point to the compose network hostnames `http`/`db`, used by the local test stack)

**Debugging integration tests**
- The test container runs a Delve server on **localhost:2345**; attach a remote debugger (Go Remote config) to this port for step-through debugging.

**Typical workflow for a new feature**
1. Add/modify code under `internal/...` or `cmd/...`.
2. Run `make lint` and `make test` locally.
3. If the feature touches DB schema, create migration with `make migrate_create name=desc` and run `make migrate`.
4. Update `doc/swagger.yml` if the API changes, then `make client` to regenerate the client.
5. Verify end-to-end behavior with integration tests:
   - `make up-integration-tests-environment`
   - `make run-integration-tests`
6. Commit, push, and let CI run the full pipeline.
