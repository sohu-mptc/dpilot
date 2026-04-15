# Installation and Deployment

This page answers one question: how to get DPILOT running.

Environment variables, database parameters, logging, and production settings are described in [Configuration](./configuration.md). They are not repeated here.

## Choose a Deployment Method

DPILOT provides three common deployment approaches:

| Deployment Method | Good For | Description |
| --- | --- | --- |
| Docker Compose | Quick trials, demos, small to medium deployments | The most direct startup path, recommended for first-time use |
| Service | Long-running server deployment | Suitable for release packages and traditional server operations |
| Build and run from source | Local development, customization, debugging | Suitable when you need to modify code or debug runtime behavior |

If you only want to verify the product first, start with Docker Compose.

## Requirements

- OS: Linux / macOS
- Docker Compose: required for container deployment
- Go 1.24+: only needed when building from source
- Node.js 20+: only needed for frontend development
- Database: SQLite, PostgreSQL, or MySQL

## Method 1: Docker Compose

This is the most suitable option for a first deployment.

### Step 1: Get the Code

```bash
git clone https://github.com/sohu-mptc/dpilot.git
cd dpilot
```

### Step 2: Prepare the Configuration File

```bash
cp .env.example .env
```

This `.env` lives in the repository root. You can keep the default settings for a quick start. SQLite is fine for evaluation. If you already have MySQL or PostgreSQL, replace the connection information in `.env`.

### Step 3: Build Images

Build the local DPILOT Server and DPILOT Web images separately first.

```bash
docker build -f docker/server/Dockerfile -t dpilot-server:latest .
docker build -f docker/web/Dockerfile -t dpilot-web:latest .
```

### Step 4: Start Services

```bash
docker compose -f docker/docker-compose.yaml up -d
```

### Step 5: Check Status

```bash
docker compose ps
```

## Method 2: Service Mode

Suitable for running DPILOT as a long-lived service on a server.

### Method 2.1: Build a Package From Source

#### Step 1: Package

```bash
git clone https://github.com/sohu-mptc/dpilot.git
cd dpilot
./package.sh
```

#### Step 2: Extract the Package

```bash
cd dist
tar -xzf dpilot_linux_*.tar.gz
cd dpilot_linux
```

#### Step 3: Prepare the Configuration

```bash
cp .env.example .env
```

Then adjust `.env` based on your database and port settings.

#### Step 4: Start and Maintain

```bash
./start.sh
./status.sh
./stop.sh
```

### Method 2.2: Deploy a Release Package

If you do not want to package locally, use the release artifact directly.

#### Step 1: Download the Release

Download the latest `dpilot-service.tar.gz` from GitHub Releases.

#### Step 2: Extract

```bash
tar -xzf dpilot-service.tar.gz
cd dpilot-service
```

#### Step 3: Prepare Configuration and Start

```bash
cp .env.example .env
./start.sh
```

## Method 3: Build and Run From Source

This method is suitable for development and debugging.

```bash
git clone https://github.com/sohu-mptc/dpilot.git
cd dpilot/server
make build
./bin/dpilot
```

If the frontend is also needed locally:

```bash
cd ../web
npm install
npm run dev
```

## Next Step

- Complete runtime settings from [Configuration](./configuration.md)
- Connect external workflow platforms from [Platform Configuration](./features/platform-config.md)
- Run the first end-to-end job from [Quick Example](../guide/quick-example.md)
