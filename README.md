# DevsConnect

A community platform for developers to publish their projects, ask other people
to contribute to them, and discuss the work in a chat room per project.

## Features

- Registration and login with bcrypt-hashed passwords and a 7-day HS256 JWT.
- Project posts with description, GitHub/deployed/demo links, a comma-separated
  technology list and an uploaded thumbnail.
- Explore feed with keyword search (name, description, technology) and a
  "most liked projects of my college" filter.
- Likes and unlikes.
- Contribution requests on a post: create, list received/sent requests, accept
  or reject, and rate a contributor.
- One chat room per post; accepting a request adds the requester to the room,
  and room members can read and send messages.
- Serves the bundled React single-page application and uploaded thumbnails from
  the same process.
- The JSON API is described by [api/openapi.yaml](api/openapi.yaml).

## Architecture

The backend is a Go 1.25 service:

```
cmd/server            configuration, database pool, migrations, HTTP server
internal/api          HTTP handlers, routing, JWT auth, JSON compatibility
internal/store        PostgreSQL access with explicit SQL (pgx/v5)
internal/store/migrations/0001_init.sql
```

- `net/http` and its method/pattern router serve the API; a small middleware
  keeps Express' case-insensitive, trailing-slash-tolerant route matching.
- PostgreSQL 16 is the only backing service. Schema migrations are embedded in
  the binary and applied at startup inside a transaction guarded by a Postgres
  advisory lock, so several instances can start at once. A database previously
  managed by Prisma (`_prisma_migrations` and the `User` table present) is
  detected and baselined instead of having DDL replayed.
- Uploaded files are stored on the filesystem (`UPLOADS_DIR`, default
  `/data/uploads` in the container) and served at `/`.
- The React frontend in `frontend/` is built with Vite and served from
  `FRONTEND_DIR` (default `/app/frontend/dist` in the container).

## Configuration

| Variable | Required | Default | Purpose |
|---|---|---|---|
| `DATABASE_URL` | yes | – | PostgreSQL DSN, e.g. `postgresql://app:app@db:5432/devsconnect?sslmode=disable` |
| `SECRET` | yes in practice | – | HMAC secret used to sign and verify login JWTs |
| `PORT` | no | `5000` | HTTP listen port |
| `UPLOADS_DIR` | no | `src/routes/uploads` | Directory for uploaded thumbnails |
| `FRONTEND_DIR` | no | `frontend/dist` | Directory of the built single-page app |

A `.env` file in the working directory is loaded when present.

## Build, test and run

### With Docker (self-contained, includes PostgreSQL)

```sh
export POSTGRES_PASSWORD=$(openssl rand -hex 16)
export SECRET=$(openssl rand -hex 32)
docker compose up --build
```

The app is then at <http://localhost:5000>. The compose file starts `db`
(PostgreSQL 16) and `app`, and persists the database and uploads in named
volumes.

### Docker image only

```sh
docker build -t devsconnect .
docker run --rm -p 5000:5000 \
  -e DATABASE_URL="postgresql://app:${POSTGRES_PASSWORD}@db:5432/devsconnect?sslmode=disable" \
  -e SECRET="$(openssl rand -hex 32)" \
  -v devsconnect-uploads:/data/uploads \
  devsconnect
```

The runtime image is distroless and runs as a non-root user, so `DATABASE_URL`
must point at a reachable PostgreSQL 16 instance (for example a container on the
same Docker network, created with `POSTGRES_USER=app`,
`POSTGRES_PASSWORD=$POSTGRES_PASSWORD`, `POSTGRES_DB=devsconnect`). Uploads are
written to `/data/uploads`; mount a volume there to keep them.

### From source

```sh
go build ./...
go test ./...                       # unit tests only
TEST_DATABASE_URL='postgresql://app:app@localhost:5432/devsconnect?sslmode=disable' go test ./...

DATABASE_URL='postgresql://app:app@localhost:5432/devsconnect?sslmode=disable' \
SECRET='dev-secret' PORT=5000 go run ./cmd/server
```

The integration tests create and use an isolated `devsconnect_test` schema in
`TEST_DATABASE_URL`; they skip themselves when it is unset.

### Frontend development

```sh
cd frontend
npm ci
npm run dev      # Vite dev server
npm run build    # writes frontend/dist, served by the Go binary
```
