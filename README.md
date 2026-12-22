# RSS Aggregator

A simple RSS aggregator API built in Go to learn Go, Postgres, migrations, and concurrency.

## Stack

- Go (`chi`, `cors`, `encoding/xml`, goroutines + `sync.WaitGroup`)
- PostgreSQL (Docker Compose)
- `goose` for SQL migrations
- `sqlc` for type-safe SQL queries

## Run Locally

1. Start Postgres:
   ```sh
   docker compose up -d
   ```

2. Create a `.env` file:
   ```env
   PORT=8000
   POSTGRES_USER=postgres
   POSTGRES_PASSWORD=postgres
   POSTGRES_DB=rssagg
   POSTGRES_PORT=5433
   DB_URL=postgres://postgres:postgres@localhost:5433/rssagg?sslmode=disable
   ```

3. Load `.env` and run migrations:
   ```sh
   set -a && source .env && set +a
   goose -dir sql/schema postgres "$DB_URL" up
   ```

4. Build and run the server:
   ```sh
   go build && ./my-rss-aggregator
   ```

The background scraper runs every minute on 10 goroutines and pulls new posts from feeds in the database.

## API Endpoints

Protected routes expect:
```text
Authorization: ApiKey <your-api-key>
```

| Method | Endpoint | Auth | What it does |
| :--- | :--- | :--- | :--- |
| `GET` | `/v1/healthz` | No | Health check |
| `GET` | `/v1/error` | No | Test error response |
| `POST` | `/v1/users` | No | Create a user (returns `api_key`) |
| `GET` | `/v1/users` | Yes | Get current user |
| `POST` | `/v1/feeds` | Yes | Add an RSS feed |
| `GET` | `/v1/feeds` | No | List all feeds |
| `POST` | `/v1/feed_follows` | Yes | Follow a feed |
| `GET` | `/v1/feed_follows` | Yes | List feeds you follow |
| `DELETE` | `/v1/feed_follows/{feedFollowID}` | Yes | Unfollow a feed |
| `GET` | `/v1/posts?limit=5` | Yes | Get posts from feeds you follow |

## Screenshots

See [docs/screenshots](./docs/screenshots/README.md) for all verification screenshots.

![Scraper logs and posts API](./docs/screenshots/04-posts/scraper-and-posts-api.jpg)

![pgAdmin posts table](./docs/screenshots/04-posts/pgadmin-posts-table.jpg)
