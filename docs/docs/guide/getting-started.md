# Installation

This page does one thing: get DPILOT running through the shortest path.

If this is your first time using DPILOT, start with Docker Compose, make sure both the Web Portal and API are reachable, and then continue to examples and concepts.

## Requirements

- **OS**: Linux / macOS
- **Docker / Docker Compose**: recommended for first-time setup
- **Go**: 1.24+, only needed for building from source
- **Node.js**: 18+, only needed for local frontend development
- **Database**: SQLite works by default; PostgreSQL or MySQL is recommended for production

## Recommended Path

If your goal is simply to get the system running, use Docker Compose directly.

Service mode and source mode are better when:

- You want to deploy the service to a fixed server
- You need local compilation, debugging, or secondary development

## Option 1: Docker Compose

This is the best option for a first trial.

### Step 1: Clone the Repository

```bash
git clone https://github.com/sohu-mptc/dpilot.git
cd dpilot
```

### Step 2: Prepare Environment Variables

```bash
cp .env.example .env
```

This `.env` lives in the repository root. The default configuration is enough to start. You can also adjust ports, passwords, and database settings in `.env`.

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

### Step 5: Check Container Status

```bash
docker compose ps
```

## Verify After Startup

After startup, you can access:

- **Web Portal**: `http://localhost:3000`
- **API**: `http://localhost:10030`

Default account:

- Username: `admin`
- Password: `admin123`

::: warning
Change the default password immediately after the first login.
:::

If login works, this step is complete. The next recommended step is to run the first job example.

## Other Deployment Modes

### Service Mode

Suitable for traditional server deployment.

```bash
git clone https://github.com/sohu-mptc/dpilot.git
cd dpilot
./package.sh
cd dist
tar -xzf dpilot_linux_*.tar.gz
cd dpilot_linux
cp .env.example .env
./start.sh
```

Common commands:

```bash
./status.sh
./stop.sh
```

### Run From Source

Suitable for local development and customization.

```bash
git clone https://github.com/sohu-mptc/dpilot.git
cd dpilot/server
make build
./bin/dpilot
```

If you also need the local frontend:

```bash
cd ../web
npm install
npm run dev
```

## More Complete Installation and Configuration

For more detailed deployment instructions, environment variables, and database configuration, continue with:

- [User Manual / Installation](../user-manual/installation.md)
- [User Manual / Configuration](../user-manual/configuration.md)

## Next Step

- If the system is already running: continue with [Quick Example](./quick-example.md)
- If you want the product model first: read [What Is DPILOT](./what-is-dpilot.md)
- If you want the runtime model: read [Core Concepts](./core-concepts.md)
