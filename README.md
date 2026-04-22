# URL Shortener (Go + Gin + Postgres + Redis + RabbitMQ)

This repo contains:
- **API service** (`main.go`) for auth, shortening, redirects, and stats
- **Worker service** (`worker/main.go`) for async click logging and link ownership events
- **Infrastructure** via Docker Compose (Postgres, Redis, RabbitMQ, API, Worker)

## 1) Prerequisites (new computer)

Install:
- [Git](https://git-scm.com/)
- [Docker Desktop](https://www.docker.com/products/docker-desktop/)
- (Optional, for local non-Docker runs) [Go 1.25+](https://go.dev/dl/)

Verify:
```powershell
git --version
docker --version
docker compose version
```

## 2) Clone the repo

```powershell
git clone https://github.com/<your-username>/url-shortner.git
cd url-shortner
```

## 3) Start everything with Docker (recommended)

From the repo root:

```powershell
docker compose up -d --build
```

This starts:
- API on `http://localhost:8080`
- PostgreSQL on `localhost:5432`
- Redis on `localhost:6399`
- RabbitMQ on `localhost:5672`
- RabbitMQ Management UI on `http://localhost:15672` (`guest` / `guest`)

## 4) Bootstrap the database schema

The app expects tables from `001_CREATE_TABLE.sql` and `002_CREATE_USERS.sql`.

Run these SQL statements once after first startup:

```powershell
docker exec -i url_db psql -U user -d shortener_db -c "CREATE EXTENSION IF NOT EXISTS pgcrypto;"

docker exec -i url_db psql -U user -d shortener_db -c "
CREATE TABLE IF NOT EXISTS urls (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    short_code VARCHAR(10) UNIQUE NOT NULL,
    original_url TEXT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS clicks (
    id SERIAL PRIMARY KEY,
    short_code VARCHAR(10) NOT NULL,
    timestamp TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    ip VARCHAR(45)
);
"

docker exec -i url_db psql -U user -d shortener_db -c "
CREATE TABLE IF NOT EXISTS users (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  username TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  failed_attempts INT NOT NULL DEFAULT 0,
  locked_until TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS sessions (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  selector TEXT NOT NULL UNIQUE,
  verifier_hash TEXT NOT NULL,
  expires_at TIMESTAMPTZ NOT NULL,
  revoked_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_sessions_selector ON sessions(selector);
CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions(user_id);

CREATE TABLE IF NOT EXISTS link_ownership (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  short_code VARCHAR(10) NOT NULL,
  UNIQUE(user_id, short_code)
);
"
```

## 5) Quick smoke test

### Register
```powershell
curl -X POST http://localhost:8080/register -H "Content-Type: application/json" -d '{"username":"demo","password":"demo123"}'
```

### Login (returns a token)
```powershell
curl -X POST http://localhost:8080/login -H "Content-Type: application/json" -d '{"username":"demo","password":"demo123"}'
```

### Create short URL
```powershell
curl -X POST http://localhost:8080/shorten -H "Content-Type: application/json" -d '{"url":"https://example.com"}'
```

### Resolve short URL
Open:
```text
http://localhost:8080/<short_code>
```

## 6) Useful Docker commands

```powershell
# Show running containers
docker compose ps

# Stream logs
docker compose logs -f api
docker compose logs -f worker

# Stop everything
docker compose down

# Stop + remove named volumes (resets DB/Rabbit data)
docker compose down -v
```

## 7) Local run without Docker (optional)

If you want to run Go binaries directly, first run Postgres/Redis/RabbitMQ yourself and then set env vars:

```powershell
$env:DB_URL="host=localhost port=5432 user=user password=password dbname=shortener_db sslmode=disable"
$env:REDIS_URL="localhost:6399"
$env:RABBIT_URL="amqp://guest:guest@localhost:5672/"
```

Run API:
```powershell
go run main.go
```

Run worker in a second terminal:
```powershell
go run worker/main.go
```

## Environment variables

Defaults are already coded for local use if variables are not set:
- `DB_URL` (default: `host=localhost port=5432 user=user password=password dbname=shortener_db sslmode=disable`)
- `REDIS_URL` (default: `localhost:6399`)
- `RABBIT_URL` (default: `amqp://guest:guest@localhost:5672/`)

In Docker Compose, service-specific values are injected automatically.
