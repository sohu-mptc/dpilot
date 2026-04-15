# DPilot Docker Deployment Guide

This guide covers how to deploy DPilot using Docker Compose.

## Table of Contents

- [Architecture Overview](#architecture-overview)
- [Prerequisites](#prerequisites)
- [Quick Start](#quick-start)
- [Configuration](#configuration)
- [Service Management](#service-management)
- [Troubleshooting](#troubleshooting)
- [Production Deployment](#production-deployment)

## Architecture Overview

The DPilot Docker Compose deployment includes the following services:

```
┌─────────────────────────────────────────────────────────────┐
│                        Docker Network                         │
│  ┌──────────────┐      ┌──────────────┐      ┌───────────┐ │
│  │      Web     │◄────►│    Server    │◄────►│  Postgres │ │
│  │  (Nginx)     │      │   (Go API)   │      │  (Database)│ │
│  │  :3000       │      │   :10030     │      │  :5432    │ │
│  └──────────────┘      └──────────────┘      └───────────┘ │
└─────────────────────────────────────────────────────────────┘
```

- **Web**: React frontend served by Nginx as static files (port 3000)
- **Server**: Go backend API service (port 10030)
- **Postgres**: PostgreSQL database (port 5432)

## Prerequisites

- Docker 20.10 or higher
- Docker Compose 2.0 or higher
- At least 2GB available memory
- At least 10GB available disk space

Check your Docker version:

```bash
docker --version
docker compose version
```

## Quick Start

### 1. Clone or Navigate to the Project Directory

```bash
cd dpilot
```

### 2. Configure Environment Variables

Copy the example environment file:

```bash
cp .env.example .env
```

Edit the `.env` file and change sensitive values (especially passwords and JWT secret):

```bash
# Generate a secure JWT_SECRET
openssl rand -hex 32
```

### 3. Start Services

```bash
docker compose -f docker/docker-compose.yaml up -d --build
```

The first startup will build images and initialize the database, which may take a few minutes.

### 3.1 Building dpilot-server and dpilot-web Individually

The following build commands should be run from the repository root:

```bash
cd /path/to/dpilot
```

Build specific services using Docker Compose:

```bash
# Build dpilot-server
docker compose -f docker/docker-compose.yaml build server

# Build dpilot-web
docker compose -f docker/docker-compose.yaml build web

# Build both images
docker compose -f docker/docker-compose.yaml build server web
```

Notes:

- The `server` service produces the `dpilot-server:latest` image
- The `web` service produces the `dpilot-web:latest` image
- Both services in `docker/docker-compose.yaml` have `build.context` set to `..`, so run from the repository root to avoid build context and relative path issues

To bypass Compose and use `docker build` directly (also from the repository root):

```bash
docker build -f docker/server/Dockerfile -t dpilot-server:latest .
docker build -f docker/web/Dockerfile -t dpilot-web:latest .
```

To inject a backend API address at build time for the frontend:

```bash
docker build -f docker/web/Dockerfile \
  --build-arg VITE_API_BASE_URL=http://your-server:10030 \
  -t dpilot-web:latest .
```

### 4. Check Service Status

```bash
docker compose -f docker/docker-compose.yaml ps
```

### 5. View Logs

```bash
# View all service logs
docker compose -f docker/docker-compose.yaml logs -f

# View specific service logs
docker compose -f docker/docker-compose.yaml logs -f server
docker compose -f docker/docker-compose.yaml logs -f web
docker compose -f docker/docker-compose.yaml logs -f postgres
```

### 6. Access the Application

- Frontend: http://localhost:3000
- Backend API: http://localhost:10030
- Default admin credentials:
  - Username: `admin`
  - Password: `admin123`

**Important**: Change the admin password immediately after your first login!

## Configuration

### Environment Variables

When you run `docker compose -f docker/docker-compose.yaml ...` from the repository root, Compose reads the `.env` file in the repository root by default. Copy from `.env.example`:

```bash
cp .env.example .env
```

Environment variables used by the main Docker Compose file:

| Variable | Description | Default |
|----------|-------------|---------|
| `POSTGRES_USER` | PostgreSQL username | postgres |
| `POSTGRES_PASSWORD` | PostgreSQL password | dpilot123456 |
| `POSTGRES_PORT` | PostgreSQL host port | 5432 |
| `SERVER_PORT` | Server host port | 10030 |
| `JWT_SECRET` | JWT signing secret | (must change) |
| `JWT_EXPIRE_HOURS` | JWT expiration time (hours) | 168 |
| `WEB_PORT` | Web host port | 3000 |
| `VITE_API_BASE_URL` | Frontend API base URL | (empty) |

### Database Initialization

The PostgreSQL container automatically executes `server/conf/init.postgres.sql` on first startup:

- Creates the `dpilot` database
- Creates all required tables
- Inserts the default admin account (admin/admin123)

### Data Persistence

Docker volumes are used for data persistence:

- `postgres_data`: PostgreSQL data
- `server_logs`: Server log files

## Service Management

### Start Services

```bash
docker compose -f docker/docker-compose.yaml up -d --build
```

### Stop Services

```bash
docker compose -f docker/docker-compose.yaml stop
```

### Restart Services

```bash
docker compose -f docker/docker-compose.yaml restart
```

### Remove Services

```bash
# Stop and remove containers (keep data)
docker compose -f docker/docker-compose.yaml down

# Stop and remove containers and volumes (delete all data!)
docker compose -f docker/docker-compose.yaml down -v
```

### Delete the PostgreSQL Data Volume Only

To delete only the `docker_postgres_data` volume, stop and remove containers first, then delete the volume:

```bash
# Stop and remove containers
docker compose -f docker/docker-compose.yaml down

# Delete the PostgreSQL data volume
docker volume rm docker_postgres_data
```

Notes:

- `docker volume rm docker_postgres_data` only deletes the PostgreSQL data volume, not other volumes
- If the volume is still in use by a container, deletion will fail, so run `docker compose ... down` first
- After deletion, database data is lost; the next `docker compose -f docker/docker-compose.yaml up -d --build` will re-initialize the database

### Rebuild Images

```bash
# Rebuild all services
docker compose -f docker/docker-compose.yaml build

# Rebuild specific services
docker compose -f docker/docker-compose.yaml build server
docker compose -f docker/docker-compose.yaml build web

# Rebuild and start
docker compose -f docker/docker-compose.yaml up -d --build
```

All commands above should be run from the repository root.

### Access Container Shells

```bash
# Enter Server container
docker compose exec server sh

# Enter Postgres container
docker compose exec postgres sh

# Enter Web (Nginx) container
docker compose exec web sh
```

### Database Operations

```bash
# Connect to the database
docker compose exec postgres psql -U postgres -d dpilot

# Backup the database
docker compose exec postgres pg_dump -U postgres dpilot > backup.sql

# Restore the database
docker compose exec -T postgres psql -U postgres dpilot < backup.sql
```

## Troubleshooting

### Services Fail to Start

```bash
# Check service status
docker compose ps

# View detailed logs
docker compose logs
```

### Database Connection Failure

Ensure the Postgres container is healthy:

```bash
docker compose ps postgres
```

Check Server logs for database connection errors:

```bash
docker compose logs server
```

### Frontend Cannot Connect to Backend

Check Nginx configuration and proxy settings:

```bash
docker compose logs web
```

Verify that `VITE_API_BASE_URL` is configured correctly.

### Port Conflicts

If a host port is already in use, change the port mapping in your `.env` file:

```env
POSTGRES_PORT=5433
SERVER_PORT=10031
WEB_PORT=3001
```

### Permission Issues

If you encounter file permission issues:

```bash
# Fix log directory permissions
chmod -R 755 server/conf
```

## Production Deployment

### Security Configuration

1. **Change all default passwords and keys**

```env
POSTGRES_PASSWORD=your_strong_password_here
JWT_SECRET=your_secure_random_string_here
```

2. **Use HTTPS**

Add SSL certificates to your Nginx configuration:

```nginx
server {
    listen 443 ssl;
    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;
    # ... other configuration
}
```

3. **Restrict Database Access**

Do not expose the Postgres port to the public network. Modify `docker-compose.yaml`:

```yaml
postgres:
  # Remove or comment out the ports section
  # ports:
  #   - "${POSTGRES_PORT:-5432}:5432"
```

### Performance Tuning

1. **PostgreSQL Configuration**

Adjust PostgreSQL configuration based on server resources.

2. **Log Rotation**

Configure log rotation to prevent disk space exhaustion.

3. **Backup Strategy**

Set up regular database backups:

```bash
# Add to crontab
0 2 * * * /path/to/backup-script.sh
```

### Monitoring

1. **Health Checks**

```bash
# Service health status
docker compose ps

# Resource usage
docker stats
```

2. **Log Aggregation**

Consider using ELK (Elasticsearch + Logstash + Kibana) or other log management systems.

## FAQ

### Q: How do I update DPilot?

```bash
# Pull the latest code
git pull

# Rebuild and restart
docker compose up -d --build
```

### Q: Where is data stored?

```bash
# View volume locations
docker volume inspect dpilot_postgres_data
docker volume inspect dpilot_server_logs
```

### Q: How do I migrate the database?

Use `docker compose exec postgres pg_dump` and `psql` for backup and restore.

### Q: Can I use an external database?

Yes! Modify the database connection settings in your `.env` file and remove the `postgres` service and its dependencies from `docker-compose.yaml`.

## Support

If you encounter issues, please check:

1. Log files: `docker compose logs`
2. Project documentation: `README.md`
3. GitHub Issues

---

**Note**: This guide assumes you are using Docker Compose in a local development environment. For production deployment, adjust settings and apply security hardening as needed.
