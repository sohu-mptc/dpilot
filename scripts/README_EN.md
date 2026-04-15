# DPILOT Deployment Guide

Chinese version: [`README.md`](README.md)

## Quick Start

### 1. Extract the Package

```bash
tar -xzf dpilot_<platform>_<version>.tar.gz
cd dpilot_<platform>
```

### 2. Configure

Copy the configuration template and edit the `.env` file:

```bash
cp .env.example .env
# Edit .env to update ports, database connection, JWT secret, and other settings
```

Main configuration items include:

```bash
# Server port (default: 10030)
SERVER_PORT=10030

# Web port (default: 3000)
WEB_PORT=3000

# Database connection
DPILOT_DB_HOST=your_db_host
DPILOT_DB_PORT=5432
DPILOT_DB_USER=postgres
DPILOT_DB_PASSWORD=your_password

# JWT settings
JWT_SECRET=your_strong_secret_key
JWT_EXPIRE_HOURS=168
```

### 3. Initialize the Database

Before first startup, initialize the database:

```bash
# Connect to PostgreSQL with psql
psql -h your_db_host -U postgres -d dpilot < server/conf/init.postgres.sql
```

Or import the SQL file with another database tool. If you use MySQL or SQLite, use the corresponding script in `server/conf/`.

### 4. Start Services

```bash
./start.sh
```

The start script will:

- Start the Server on `http://0.0.0.0:10030`
- Start the Web service on `http://0.0.0.0:3000`
- Reverse proxy same-origin Web requests under `/v1/api/*` to the local Server
- Create log files under `server/log/`

### 5. Access the Application

Open your browser and visit:

- Web UI: `http://localhost:3000`
- Server API: `http://localhost:10030`

### 6. Stop Services

```bash
./stop.sh
```

## Directory Structure

```text
dpilot_<platform>/
├── README.md                  # Chinese deployment guide
├── README_EN.md               # English deployment guide
├── .env.example               # Configuration template
├── .env                       # Actual configuration file
├── start.sh                   # Start script
├── stop.sh                    # Stop script
├── server/
│   ├── dpilot                 # Server binary (Linux/Mac)
│   ├── conf/
│   │   ├── init.postgres.sql  # PostgreSQL initialization script
│   │   ├── init.mysql.sql     # MySQL initialization script
│   │   ├── init.sqlite.sql    # SQLite initialization script
│   │   └── log_conf.json      # Logging configuration
│   └── log/                   # Log directory
└── web/
    ├── dist/                  # Built frontend assets
    └── ...
```

## Configuration Notes

All runtime settings are defined in `.env`.

### Change Ports

```bash
SERVER_PORT=8080
WEB_PORT=8000
```

Then restart the services:

```bash
./stop.sh
./start.sh
```

### Change Database Connection

```bash
DPILOT_DB_HOST=your_database_host
DPILOT_DB_PORT=5432
DPILOT_DB_USER=your_username
DPILOT_DB_PASSWORD=your_password
```

### Change the JWT Secret

```bash
JWT_SECRET=your_very_strong_secret_key_here
JWT_EXPIRE_HOURS=168
```

## Logs

Service logs are stored in `server/log/`:

```bash
# Server log
tail -f server/log/server.log

# Web log
tail -f server/log/web.log
```

## Troubleshooting

### Port Already in Use

If startup fails because a port is already occupied:

1. Change the port values in `.env`
2. Or stop the other service using that port

### Database Connection Failed

Check:

1. Whether the database service is running
2. Whether the database configuration in `.env` is correct
3. Whether the database user has the required permissions
4. Whether firewall rules allow the connection

### Web Cannot Reach Server

Check:

1. Whether the Server is running normally by reviewing `server/log/server.log`
2. Whether the Server port is correct
3. Whether firewall rules allow the connection

## System Requirements

- Linux: glibc 2.17+
- macOS: 10.12+
- Database: PostgreSQL 9.6+
- Browser: latest Chrome, Firefox, Safari, or Edge

## Supported Platforms

- Linux (`x86_64`)
- macOS (Intel `x86_64`)
- macOS (Apple Silicon `arm64`)

## Changelog

See `CHANGELOG.md` for version updates.

## License

MIT License

## Support

If you run into issues, check the project documentation or open an issue.
