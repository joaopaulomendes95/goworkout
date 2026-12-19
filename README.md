# TaskNest

A distraction-free task manager for people who don't need complicated project management.

TaskNest keeps tasks, deadlines, priorities, projects and labels in a calm workspace with a daily
overview, List and Kanban board views, and simple recurring tasks.

## Features

- Tasks with deadlines, priorities, status, notes, projects and labels.
- Recurring tasks: completing a recurring task advances its next due date.
- Today overview with overdue, due today, upcoming and completed-today sections.
- Tasks page with List and Board views.
- Projects and labels management.
- Light and dark theme, responsive sidebar/mobile navigation.
- All forms work without JavaScript.

## Technology Stack

- **Backend**: Go with Chi router
- **Frontend**: SvelteKit 3 + Svelte 5 + Tailwind CSS 4, data through remote functions
  (`*.remote.ts`, enabled by `experimental.remoteFunctions` in `frontend/vite.config.ts`)
- **UI**: shadcn-svelte-style components with `bits-ui` primitives and `@lucide/svelte` icons
- **Database**: PostgreSQL with Goose migrations
- **Authentication**: Custom token-based auth (HttpOnly cookie on the frontend)

## Project Structure

Each half builds and ships on its own:

- `backend/` - Go API, migrations, tests, Dockerfiles and local env example.
- `frontend/` - SvelteKit app; its Node server reads `API_URL` at runtime.
- `docker-compose.dev.yml` / `docker-compose.prod.yml` - run both together.

Backend layout:

- `cmd/app` - entry point
- `internal/api` - REST handlers (users, tokens, tasks, projects, labels)
- `internal/store` - data access
- `internal/server` - routes and server config
- `internal/middleware` - auth middleware
- `migrations/` - embedded PostgreSQL schema migrations (`00008_tasknest.sql` replaces the old
  workout tables with tasks, projects and labels)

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

`curls.txt` has requests for auth, tasks, projects, labels and profile.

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
CI runs it against its own PostgreSQL service.

---

## Deploy

The two halves deploy separately. The browser only talks to the frontend, and the frontend's
Node server talks to the API, so a split deployment needs no CORS setup and no token in browser
JavaScript. Set `API_URL` (frontend) to the API's public URL and `ALLOWED_ORIGIN`
(backend) to the frontend's public URL. The API accepts the browser address from the frontend
only when the request comes from a trusted proxy range (loopback and private networks by
default); set `TRUSTED_PROXY_CIDRS` to the frontend's egress range when it is not private so
login rate limits follow each browser. When the frontend itself runs behind a reverse proxy,
set adapter-node's `ADDRESS_HEADER` (for example `X-Forwarded-For`) and `XFF_DEPTH` so its
`getClientAddress()` returns each browser's address instead of the proxy's. Keep the API
reachable only from the frontend (or a proxy that strips a client-supplied
`X-Tasknest-Client-IP` header); otherwise direct callers can choose their own rate-limit bucket.

### Backend alone

```bash
docker build -t tasknest-api ./backend

docker run -p 8080:8080 \
  -e GOWORKOUT_DB_HOST=db.example.com \
  -e GOWORKOUT_DB_PORT=5432 \
  -e GOWORKOUT_DB_DATABASE=goworkout \
  -e GOWORKOUT_DB_USERNAME=goworkout \
  -e GOWORKOUT_DB_PASSWORD=secret \
  -e GOWORKOUT_DB_SCHEMA=public \
  -e GOWORKOUT_DB_SSLMODE=require \
  -e ALLOWED_ORIGIN=https://app.example.com \
  tasknest-api
```

Migrations run on start, so the database only has to exist. The image is a static binary running
as a non-root user. `GET /health` reports the database status for a probe. Migration 8 drops the
old workout tables; back up old data before upgrading a database you want to keep.

### Frontend alone

```bash
docker build -t tasknest-web ./frontend

docker run -p 3000:3000 \
  -e API_URL=https://api.example.com \
  -e ORIGIN=https://app.example.com \
  tasknest-web
```

This is a Node server, not static files: the auth token lives in an HttpOnly cookie and every
API call is made server-side. `API_URL` is read at runtime, and `ORIGIN` must be the public URL
of this app (adapter-node uses it for redirects and its origin check).

### Both together

```bash
cp .env.example .env
docker compose -f docker-compose.prod.yml up --build
```

Frontend on <http://localhost:3000>. The API is only reachable inside the compose network and the
database is not published to the host. Replace the example `GOWORKOUT_DB_PASSWORD` before running
this outside localhost.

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
