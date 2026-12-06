# GoPress — prototype: MySQL direct (experimental)

This branch of [GoPress](https://github.com/oxipress/gopress) is a small WordPress 7.1.5–compatible server that reads a stock WordPress MySQL/MariaDB database directly. It is written in Go, built side by side with the
[Rust edition](https://github.com/oxipress/oxipress) so both can be compared
on the same database, the same URLs and the same compatibility tests. The live
comparison is on **<https://oxipress.github.io/>**.

## Rules

- **Byte-for-byte or 501.** Every response must match what WordPress 7.1.5
  (PHP) returns for the same database and request. Anything not ported yet
  answers `501 Not Implemented`, never an approximation, so a proxy can send
  the request to another backend.
- Reads a regular WordPress database (MySQL/MariaDB) with any table prefix.
- JSON goes through `internal/phpjson`, which reproduces PHP's `json_encode()`
  (escaped slashes, `\uXXXX` for non-ASCII, ordered keys).

## Status

| Area | State |
|---|---|
| REST `GET /wp/v2/categories`, `/wp/v2/tags` | done: `page`, `per_page`, `order`, `orderby`, `hide_empty`, `parent`, `search`, `slug`, `include`, `exclude`; `Link`/`X-WP-Total` headers |
| Rest of the REST API, front end, wp-admin, XML-RPC, feeds | 501 |

Known hard parts for Go: WordPress relies on PCRE features (lookbehind,
possessive quantifiers) that Go's `regexp` (RE2) lacks, e.g. in
`wptexturize()`, `wpautop()` and the shortcode parser. They need hand-written
scanners or a backtracking engine.

## Run

```bash
go build -o oxipress ./cmd/oxipress
OXIPRESS_DSN='user:pass@tcp(127.0.0.1:3306)/wordpress' OXIPRESS_TABLE_PREFIX=wp_ ./oxipress
curl http://127.0.0.1:8081/wp-json/wp/v2/categories
```

## License

GPL-2.0-or-later (it ports WordPress behavior). See [LICENSE](LICENSE).
