## Pagination (Go) — Cursor and Page examples

### Overview

This is a tiny HTTP service demonstrating two common pagination strategies over a simple `articles` resource backed by SQLite:

- Cursor-based pagination (`/articles/cursor`)
- Page/offset-based pagination (`/articles/page`)

It uses Go's standard library HTTP server and a single table stored in `app.db`. The database and index are auto-created on startup if they don't exist.

### Tech stack

- **Language**: Go (module targets Go 1.25)
- **DB**: SQLite via `github.com/mattn/go-sqlite3`

### Quick start

1. Requirements

- Go toolchain (matching the version in `go.mod` or newer)
- CGO enabled (default on Linux/macOS) with a C compiler for `go-sqlite3`

2. Run the server

```bash
go run ./cmd/server
```

The server listens on `http://localhost:8080`.

3. (Optional) Seed some data
   Use the SQLite CLI to insert a few rows:

```bash
sqlite3 app.db "INSERT INTO articles (title, created_at) VALUES ('Hello World', strftime('%s','now'));"
sqlite3 app.db "INSERT INTO articles (title, created_at) VALUES ('Another Post', strftime('%s','now','-1 minute'));"
sqlite3 app.db "INSERT INTO articles (title, created_at) VALUES ('Older Post', strftime('%s','now','-2 minutes'));"
```

### Database

The app stores data in `app.db` and enables WAL journaling and a busy timeout. On startup it ensures this schema:

```sql
CREATE TABLE IF NOT EXISTS articles (
  id INTEGER PRIMARY KEY,
  title TEXT NOT NULL,
  created_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_articles_created_at_id
  ON articles(created_at DESC, id DESC);
```

`created_at` is an integer Unix timestamp (seconds).

### API

Base URL: `http://localhost:8080`

#### GET /articles/cursor

Cursor-based pagination ordered by `(created_at DESC, id DESC)`.

- **Query params**

  - `limit` (int, optional): number of items to return. Defaults to 20. Range: 1–100.
  - `after` (string, optional): cursor returned by the previous page.

- **Response**

```json
{
  "data": [{ "id": 3, "title": "Hello World", "created_at": 1720000000 }],
  "next_cursor": "..." // omitted when there is no next page
}
```

- **Headers**

  - `Link: <URL>; rel="next"` is included when there is a next page.

- **Cursor format**
  The cursor is a URL-safe base64 encoding of `created_at:id` from the last item of the current page. It is opaque to clients.

- **Examples**

```bash
# First page (20 items)
curl -i "http://localhost:8080/articles/cursor?limit=20"

# Next page using the Link header's next URL (or the next_cursor value)
curl -i "http://localhost:8080/articles/cursor?after=BASE64_CURSOR&limit=20"
```

#### GET /articles/page

Page/offset-based pagination ordered by `(created_at DESC, id DESC)`.

- **Query params**

  - `page` (int, optional): 1-based page index. Defaults to 1.
  - `per_page` (int, optional): items per page. Defaults to 20. Range: 1–100.

- **Response**

```json
{
  "data": [{ "id": 3, "title": "Hello World", "created_at": 1720000000 }],
  "page": 1,
  "per_page": 20,
  "total_pages": 10
}
```

- **Examples**

```bash
# Page 1
curl -i "http://localhost:8080/articles/page?page=1&per_page=20"

# Page 2
curl -i "http://localhost:8080/articles/page?page=2&per_page=20"
```

### Project layout

- `cmd/server` — HTTP server entrypoint
- `internal/db` — DB initialization and schema
- `internal/http/handler` — HTTP handlers for both pagination styles
- `internal/http/dto` — response DTOs
- `internal/model` — domain models
- `internal/pkg/httputil` — small HTTP helpers (JSON, Link header, cursor encode/decode)
