# Server

`server/` is the Go backend service of DPILOT. It is responsible for authentication, platform configuration management, job execution, progress tracking, and the APIs consumed by the Web Portal.

Chinese version: [`README.md`](README.md)

For project-level introduction, deployment instructions, and user documentation, see [`../README.md`](../README.md) and [`../docs/docs/en/`](../docs/docs/en/).

## Requirements

- Go 1.24+
- One available database from PostgreSQL, MySQL, or SQLite

## Common Commands

```bash
cd server
make mod-download
make fmt
make vet
make test
make build
```

After building, run:

```bash
./bin/dpilot
```

## Makefile Targets

- `make build`: build the main service binary
- `make test`: run tests
- `make coverage`: generate a coverage report
- `make fmt`: run `gofmt`
- `make vet`: run `go vet`
- `make release`: build multi-platform release binaries

## Directory Structure

```text
server/
├── cmd/dpilot/        # Service entry point
├── conf/              # Initialization SQL and logging configuration
├── pkg/               # Core business logic and platform integrations
├── Makefile
├── go.mod
└── go.sum
```

## Configuration and Initialization

- Database initialization scripts are located under `server/conf/`
- Docker Compose loads `server/conf/init.postgres.sql` by default
- Logging configuration is stored in `server/conf/log_conf.json`

## Development Notes

- The HTTP service starts from `cmd/dpilot/`
- Core business logic and platform integrations are concentrated under `pkg/`
- If you change database initialization behavior, also review the SQL scripts in `server/conf/`
- The root-level [`../package.sh`](../package.sh) script packages the service binary together with initialization files under `server/conf/`
