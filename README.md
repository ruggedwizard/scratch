# RSS Aggregator

A small REST API and background scraper written in Go, built with
[chi](https://github.com/go-chi/chi) and [sqlc](https://sqlc.dev/). Users can
subscribe to RSS feeds and the server periodically fetches new posts from them
and stores them in PostgreSQL.

## Features

- Create users and get an auto-generated API key
- Authenticate requests with an `Authorization: ApiKey <key>` header
- Register an RSS feed and follow/unfollow feeds
- Background scraper that fetches feeds on a schedule and stores posts
- JSON API, CORS enabled

## Project Layout

```
.
├── main.go                     # entrypoint, router setup, DB connection, starts scraper
├── handler_user.go             # create / get user handlers
├── handler_feed.go             # create / list feeds handlers
├── handler_feed_follows.go     # follow / list / unfollow feed handlers
├── handler_err.go              # sample error endpoint
├── handler_readiness.go        # health check endpoint
├── middleware_auth.go          # API key auth middleware
├── models.go                   # JSON response models and DB → API converters
├── json.go                     # JSON response helpers
├── rss.go                      # RSS XML parsing and HTTP fetching
├── scrapper.go                 # background feed scraper
├── internal/
│   ├── auth/                   # API key header parsing
│   └── database/               # sqlc-generated query code (do not edit)
├── sql/
│   ├── schema/                 # goose migrations
│   └── queries/                # sqlc query definitions
├── sqlc.yaml                   # sqlc configuration
└── vendor/                     # vendored dependencies
```

## Requirements

- Go 1.26+
- PostgreSQL
- [goose](https://github.com/pressly/goose) (for applying migrations)
- [sqlc](https://sqlc.dev/) (only if you change queries in `sql/queries/`)

## Getting Started

1. Clone the repository and move into it:

   ```bash
   git clone <repo-url> rssagg
   cd rssagg
   ```

2. Create a `.env` file (see `.env.sample`):

   ```env
   PORT=8080
   DB_URL=postgres://user:password@localhost:5432/rssagg?sslmode=disable
   ```

3. Apply the database migrations:

   ```bash
   goose -dir sql/schema postgres "$DB_URL" up
   ```

4. Run the server:

   ```bash
   go build -o rssagg .
   ./rssagg
   ```

   You should see the server listening on the configured port, and the scraper
   starting up in the background.

## API

All routes are mounted under `/v1`. Endpoints marked with 🔒 require the
`Authorization: ApiKey <api_key>` header.

| Method | Path                          | Auth | Description                    |
| ------ | ----------------------------- | ---- | ------------------------------ |
| GET    | `/v1/healthz`                 |      | Health check                   |
| GET    | `/v1/err`                     |      | Sample error response          |
| POST   | `/v1/users`                   |      | Create a user, returns API key |
| GET    | `/v1/users`                   | 🔒   | Get the current user           |
| POST   | `/v1/feeds`                   | 🔒   | Create a feed                  |
| GET    | `/v1/feeds`                   |      | List all feeds                 |
| POST   | `/v1/feed_follows`            | 🔒   | Follow a feed                  |
| GET    | `/v1/feed_follows`            | 🔒   | List feeds the user follows    |
| DELETE | `/v1/feed_follows/{feedFollowID}` | 🔒 | Unfollow a feed             |

### Examples

Create a user:

```bash
curl -X POST http://localhost:8080/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name": "Alice"}'
```

Create a feed (replace `<api_key>` and the URL):

```bash
curl -X POST http://localhost:8080/v1/feeds \
  -H "Authorization: ApiKey <api_key>" \
  -H "Content-Type: application/json" \
  -d '{"name": "Wags Lane", "url": "http://wagslane.dev/index.xml"}'
```

List feeds:

```bash
curl http://localhost:8080/v1/feeds
```

Follow a feed:

```bash
curl -X POST http://localhost:8080/v1/feed_follows \
  -H "Authorization: ApiKey <api_key>" \
  -H "Content-Type: application/json" \
  -d '{"feed_id": "<feed_id>"}'
```

## Scraper

`startScraping` runs in a goroutine when the server starts. Every minute it
selects the `N` feeds that have been fetched least recently (never-fetched
feeds first), fetches each one concurrently, parses its RSS XML, and inserts
any new posts into the `posts` table. Duplicate post URLs are skipped.

The concurrency and interval are configured in `main.go`:

```go
go startScraping(db, 10, time.Minute)
```

## Database Workflow

Queries live in `sql/queries/` and are compiled into `internal/database/` by
sqlc:

```bash
sqlc generate
```

Schema changes are added as numbered goose migrations in `sql/schema/` and
applied with `goose`:

```bash
goose -dir sql/schema postgres "$DB_URL" up
```

## Dependencies

- [go-chi/chi](https://github.com/go-chi/chi) — HTTP router
- [go-chi/cors](https://github.com/go-chi/cors) — CORS middleware
- [google/uuid](https://github.com/google/uuid) — UUID generation
- [joho/godotenv](https://github.com/joho/godotenv) — `.env` loading
- [lib/pq](https://github.com/lib/pq) — PostgreSQL driver
