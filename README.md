# urlshort

A minimal URL shortener service written in Go. Stores mappings in memory and
exposes a small JSON/HTTP API.

## Requirements

- Go 1.22+

## Running

```sh
make run
# or
go run ./cmd/server
```

The server listens on `:8080` by default; override with the `ADDR` environment
variable.

### Docker

```sh
docker build -t urlshort .
docker run --rm -p 8080:8080 urlshort
```

## API

| Method | Path            | Description                                 |
|--------|-----------------|---------------------------------------------|
| POST   | `/shorten`      | Shorten a URL. Body: `{"url": "https://…"}`  |
| GET    | `/{code}`       | Redirect to the original URL (counts a hit) |
| GET    | `/{code}/stats` | Visit count for a short code                |
| GET    | `/healthz`      | Health check                                |

Example:

```sh
curl -s -X POST localhost:8080/shorten -d '{"url":"https://example.com"}'
# {"code":"aB3xY9z"}

curl -i localhost:8080/aB3xY9z
# HTTP/1.1 302 Found

curl -s localhost:8080/aB3xY9z/stats
# {"code":"aB3xY9z","hits":1}
```

## Development

```sh
make test   # run tests
make lint   # go vet
make build  # build binary into bin/
```

## Project layout

- `cmd/server` — application entrypoint
- `internal/shortener` — HTTP handlers and shortening logic
- `internal/storage` — storage interface and in-memory implementation
