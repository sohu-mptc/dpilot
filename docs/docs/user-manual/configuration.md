# Configuration

This page answers one question: how to configure the DPILOT service itself.

This layer covers database connectivity, service listening, JWT, and logging. Dify, DPilot, and N8N access settings are not part of this layer and are documented under [Platform Configuration](./features/platform-config.md).

## How Configuration Is Loaded

DPILOT can load configuration from environment variables or a `.env` file.

Common usage:

- Development or single-node deployment: use `.env`
- Containers or server environments: inject environment variables

If both exist, environment variables usually take precedence. To avoid drift, use one main method consistently within the same deployment environment.

## Minimal Working Configuration

```env
# Database
DB_TYPE=postgres
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your-password
DB_NAME=dpilot
DB_SSL_MODE=disable

# Service
SERVER_PORT=10030
SERVER_HOST=0.0.0.0
GIN_MODE=release

# Auth
JWT_SECRET=change-this-in-production
JWT_EXPIRE_HOURS=24

# Logging
LOG_LEVEL=info
LOG_MAX_SIZE=64
LOG_MAX_BACKUPS=10
LOG_MAX_AGE=30
```

## Configuration Items

### Database

| Variable | Default | Description |
| --- | --- | --- |
| `DB_TYPE` | `postgres` | Database type, typically `postgres` or `mysql` |
| `DB_HOST` | `localhost` | Database host |
| `DB_PORT` | `5432` | Database port |
| `DB_USER` | `postgres` | Database user |
| `DB_PASSWORD` | - | Database password |
| `DB_NAME` | `dpilot` | Database name |
| `DB_SSL_MODE` | `disable` | SSL mode |

### Service

| Variable | Default | Description |
| --- | --- | --- |
| `SERVER_PORT` | `10030` | Service port |
| `SERVER_HOST` | `0.0.0.0` | Service bind address |
| `GIN_MODE` | `debug` | Runtime mode. `release` is recommended for production |

### Authentication

| Variable | Default | Description |
| --- | --- | --- |
| `JWT_SECRET` | - | JWT secret. Must be set explicitly in production |
| `JWT_EXPIRE_HOURS` | `24` | Token expiration in hours |

### Logging

| Variable | Default | Description |
| --- | --- | --- |
| `LOG_LEVEL` | `info` | Log level: `debug` / `info` / `warn` / `error` |
| `LOG_MAX_SIZE` | `64` | Max size of one log file in MB |
| `LOG_MAX_BACKUPS` | `10` | Number of rotated log files to keep |
| `LOG_MAX_AGE` | `30` | Log retention in days |

## Common Database Examples

### PostgreSQL

```env
DB_TYPE=postgres
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your-password
DB_NAME=dpilot
DB_SSL_MODE=disable
```

### MySQL

```env
DB_TYPE=mysql
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your-password
DB_NAME=dpilot
```

## Production Recommendations

- Do not keep the default admin password
- Set `JWT_SECRET` explicitly and do not reuse the example value
- Set `GIN_MODE=release`
- Adjust log retention based on disk capacity
- Inject database credentials and JWT secrets securely rather than hard-coding them in the repository

## Boundary Between This Page and Platform Configuration

### This Page Covers

- How the DPILOT service connects to its own database
- Service address, port, logging, and auth settings
- Whether the service itself can start correctly after deployment

### Platform Configuration Covers

- Dify, DPilot, and N8N connection settings
- How those platforms are called by functions and jobs
- Whether those platform capabilities can be reused from the console

See [Platform Configuration](./features/platform-config.md).
