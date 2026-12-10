# rest

A small Go HTTP server with a PostgreSQL database, run with Docker Compose.

## Services

| Service | Container  | Port (host) | Description            |
|---------|------------|-------------|------------------------|
| `api`   | `rest-api` | 8080        | Go HTTP server         |
| `db`    | `rest-db`  | 5432        | PostgreSQL 17 (alpine) |

## Requirements

- Docker with Docker Compose v2 (`docker compose version`)
- Optional: Go 1.24+ if you want to run the server outside Docker
- Optional: `psql` on your machine if you don't want to use the container's client

## Quick start

```sh
# Build and start the API and the database in the background
make up

# Check the API
make get
```

Stop everything:

```sh
make down
```

## Database

### Default credentials

These are development defaults defined in `docker-compose.yaml`:

| Setting  | Default |
|----------|---------|
| Host     | `localhost` (from your machine), `db` (from other containers) |
| Port     | `5432` |
| User     | `rest` |
| Password | `rest` |
| Database | `rest` |

To use different values, set `POSTGRES_USER`, `POSTGRES_PASSWORD` and `POSTGRES_DB` in your shell or in a `.env` file next to `docker-compose.yaml`. Compose reads `.env` automatically.

> Changing these values after the first start has no effect on an existing volume. Remove the volume to re-initialize (see [Reset the database](#reset-the-database)).

### Start only the database

```sh
docker compose up -d db
```

Check that it is healthy:

```sh
docker compose ps db
```

### Log in with `psql`

**Option 1: from inside the container** (no client install needed):

```sh
docker exec -it rest-db psql -U rest -d rest
```

**Option 2: from your machine** (requires `psql`, e.g. `brew install libpq`):

```sh
psql "postgres://rest:rest@localhost:5432/rest"
```

Or with separate flags (you'll be prompted for the password):

```sh
psql -h localhost -p 5432 -U rest -d rest
```

### Useful `psql` commands

| Command   | What it does              |
|-----------|---------------------------|
| `\l`      | List databases            |
| `\dt`     | List tables               |
| `\d name` | Describe a table          |
| `\du`     | List roles                |
| `\?`      | Help for backslash commands |
| `\q`      | Quit                      |

### Connection string for code

```
postgres://rest:rest@localhost:5432/rest?sslmode=disable
```

From another container in the same compose project, use host `db` instead of `localhost`.

### Logs

```sh
docker compose logs -f db
```

### Reset the database

This deletes all data in the `pgdata` volume:

```sh
docker compose down -v
docker compose up -d db
```

## Running the Go server without Docker

Start the database with Docker, then run the server on your machine:

```sh
docker compose up -d db
make run
```

`make run` uses `PORT` (default `8080`):

```sh
make run PORT=9000
```

## Make targets

Run `make help` to see this list.

| Target  | Description                                   |
|---------|-----------------------------------------------|
| `run`   | Run the server locally with `go run`          |
| `build` | Build the binary into `./bin`                 |
| `test`  | Run Go tests                                  |
| `up`    | Build and start the stack (`docker compose up -d --build`) |
| `down`  | Stop and remove the stack                     |
| `logs`  | Follow compose logs                           |
| `get`   | Send `GET /hello` to the API                  |
| `clean` | Remove `./bin`                                |

## Endpoints

| Method | Path     | Response                            |
|--------|----------|-------------------------------------|
| GET    | `/hello` | `{"message":"hello from rest"}`     |

## Project layout

```
.
├── Dockerfile            # Multi-stage build for the API
├── docker-compose.yaml   # api and db services
├── Makefile              # Common commands
├── main.go               # HTTP server
├── go.mod
└── README.md
```
