# go-web-crawler

A small concurrent web crawler in Go, standard library only. Give it a URL and
it walks the site with a bounded number of worker goroutines, staying on the
host it started from, and prints each page's title and how many links it had.
Off-host links, fragments and non-HTTP links are skipped, and the page count
is capped (`-max`).

Practice project while learning Go concurrency; not production code and not
part of any job or team project. The HTML "parsing" is string scanning, which
is fine for a learning exercise and not fine for the real web.

## Run

```
go run . -max 20 https://example.com
```

## Test

```
go test ./...
```

The tests spin up a local `httptest` site with three linked pages and check
that the crawler visits all of them, stays on the host, honors the page cap,
records HTTP errors, and resolves relative links correctly.
