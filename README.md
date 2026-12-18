# goworkout

This project is a basic web application to track workouts.
Its a study subject to get familiar with GO, and frontend in general.

Special thanks to:

- https://github.com/Melkeydev/go-blueprint
- https://github.com/go-chi/chi
- https://github.com/air-verse/air
- https://github.com/tailwindlabs/tailwindcss
- https://github.com/neovim/neovim

Some way or another, these projects were either used as a reference or inspiration

## Technology Stack

- **Backend**: Go with Chi router
- **Frontend**: SvelteKit + Tailwind CSS, data through remote functions (`*.remote.ts`,
  enabled by `experimental.remoteFunctions` — the flag is in `frontend/vite.config.ts`)
- **Database**: PostgreSQL with Goose migrations
- **Authentication**: Custom token-based auth (HttpOnly cookie on the frontend)

## Project Structure

Each half builds and ships on its own:

- `backend/` - Go API. `Dockerfile`, `Dockerfile.dev`, `.air.toml`, migrations and tests live here.
- `frontend/` - SvelteKit app. `Dockerfile` builds a Node server; it reads `API_URL` at runtime.
- `docker-compose.dev.yml` / `docker-compose.prod.yml` - run both together.

Backend layout:

- `cmd/app` - entry point
- `internal/api` - REST handlers
- `internal/store` - data access
- `internal/server` - routes and server config
- `internal/middleware` - auth middleware
- `migrations/` - embedded PostgreSQL schema migrations

## Requirements

- Go 1.26 or higher
- Node 22 or higher (SvelteKit 3 needs it)
- PostgreSQL 14+
- Docker (optional)

---

## Develop

### One command (Docker)

```bash
cp .env.example .env
make dev
```

- Frontend: <http://localhost:5173> (hot reload)
- API: <http://localhost:8080> (`air` rebuilds and restarts on save)
- Database: PostgreSQL on port 5432
- `Ctrl+C` stops all three. `make dev-down` if something is left running.

The database is only started once; edits to Go or Svelte files need no restart.

### Without Docker

Two terminals, both hot reloading:

```bash
# once: point the API at a database you run yourself
cp backend/.env.example backend/.env
cp frontend/.env.example frontend/.env   # API_URL=http://localhost:8080

make watch                               # terminal 1: API, rebuilt by air
npm run dev --prefix frontend            # terminal 2: frontend
```

### Poking the API

`curls.txt` has the requests for every endpoint (register, login, workouts, profile, logout).

---

## Test

CI runs exactly this on every push (`.github/workflows/check.yml`).

```bash
make check                                # every check below, in one command
make test                                 # unit tests, no database needed
make itest                                # integration test, needs the database from `make dev`
npm test --prefix frontend                # frontend unit tests (node --test)
npm run check --prefix frontend           # types and Svelte diagnostics
npm run lint --prefix frontend            # prettier + eslint
```

`make itest` talks to the database configured in `backend/.env` and removes the users it creates.

---

## Deploy

The two halves deploy separately. The browser only talks to the frontend, and the frontend's
Node server talks to the API, so a split deployment needs no CORS setup and no token in
browser JavaScript. Set `API_URL` (frontend) to the API's public URL and `ALLOWED_ORIGIN`
(backend) to the frontend's public URL.

### Backend alone

```bash
docker build -t goworkout-api ./backend

docker run -p 8080:8080 \
  -e GOWORKOUT_DB_HOST=db.example.com \
  -e GOWORKOUT_DB_PORT=5432 \
  -e GOWORKOUT_DB_DATABASE=goworkout \
  -e GOWORKOUT_DB_USERNAME=goworkout \
  -e GOWORKOUT_DB_PASSWORD=secret \
  -e GOWORKOUT_DB_SCHEMA=public \
  -e GOWORKOUT_DB_SSLMODE=require \
  -e ALLOWED_ORIGIN=https://app.example.com \
  goworkout-api
```

Migrations run on start, so the database only has to exist. The image is a static binary
running as a non-root user. `GET /health` reports the database status for a probe.

### Frontend alone

```bash
docker build -t goworkout-web ./frontend

docker run -p 3000:3000 \
  -e API_URL=https://api.example.com \
  -e ORIGIN=https://app.example.com \
  goworkout-web
```

This is a Node server, not static files: the auth token lives in an HttpOnly cookie and every
API call is made server-side. `API_URL` is read at runtime, and `ORIGIN` must be the public
URL of this app (adapter-node uses it for redirects and its origin check).

### Both together

```bash
cp .env.example .env
docker compose -f docker-compose.prod.yml up --build
```

Frontend on <http://localhost:3000>. The API is only reachable inside the compose network; the database is not published to the host. Replace the example `GOWORKOUT_DB_PASSWORD` before running this outside localhost.

---

## Makefile

| Target | What it does |
| --- | --- |
| `make dev` | Database + API + frontend, all hot reloading |
| `make dev-down` | Stop those containers |
| `make watch` | API only, rebuilt by air, for the no-Docker loop |
| `make check` | gofmt, vet, Go tests, frontend tests, types, lint and build |
| `make test` | Unit tests |
| `make itest` | Integration test against PostgreSQL |
| `make build` | Compile the API binary to `backend/main` |
| `make clean` | Remove the compiled binary |
